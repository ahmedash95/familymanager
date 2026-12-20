package scans

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/scanner"
	"app/services"
)

type StoreScanForm struct {
	ProfileID        *int64 `json:"profile_id"`
	DocumentEntityID *int64 `json:"document_entity_id"`
	Source           string `json:"source"`
	ColorMode        string `json:"color_mode"`
	Resolution       int64  `json:"resolution"`
}

func (f *StoreScanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProfileID, model.Exists[models.Profile]()),
		rule.Field(&f.DocumentEntityID, model.Exists[models.DocumentEntity]()),
		rule.Field(&f.Source, rule.Required, rule.In(scanner.SourceFlatbed, scanner.SourceFeeder)),
		rule.Field(&f.ColorMode, rule.Required, rule.In(scanner.ColorModeColor, scanner.ColorModeGrayscale)),
		rule.Field(&f.Resolution, rule.Required, rule.In(int64(100), int64(200), int64(300), int64(600))),
	)
}

type scanError struct {
	Code    scanner.Code `json:"code"`
	Message string       `json:"message"`
}

type scanResponse struct {
	models.Scan
	Pages       []models.ScanPage        `json:"pages"`
	Error       *scanError               `json:"error"`
	Suggestions *actions.ScanSuggestions `json:"suggestions"`
}

// Store starts a new scan. The pages arrive in the background; Show reports progress.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreScanForm]()
	if err != nil {
		return web.Fail(err)
	}

	scan := models.Scan{
		ProfileID:        form.ProfileID,
		DocumentEntityID: form.DocumentEntityID,
		Status:           models.ScanStatusConnecting,
		Source:           form.Source,
		ColorMode:        form.ColorMode,
		Resolution:       form.Resolution,
	}
	if err := actions.CreateScan(r, &scan); err != nil {
		return web.Fail(err)
	}
	run, ok := services.From(r).ScanRuns.Start(scan.ID, true)
	if !ok {
		if err := actions.DeleteScan(r, scan.ID); err != nil {
			return web.Fail(err)
		}
		return Busy()
	}
	r.Background(func(ctx context.Context) error {
		return actions.RunScan(ctx, run, scan, nil)
	})
	return Render(r, scan).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("scan")
	if err != nil {
		return web.Fail(err)
	}
	scan, err := actions.FindScan(r, services.From(r).ScanRuns, id)
	if err != nil {
		return web.Fail(err)
	}
	return Render(r, scan)
}

// Update finishes the scanning part: the pages are read and the form values suggested.
func Update(r *web.Request) *web.Response {
	scan, err := model.FromRoute[models.Scan](r)
	if err != nil {
		return web.Fail(err)
	}
	pages, err := actions.ScanPages(r, scan.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(pages) == 0 {
		return web.Invalid("pages", "Scan at least one page first.")
	}

	run, ok := services.From(r).ScanRuns.Start(scan.ID, false)
	if !ok {
		return Busy()
	}
	scan, err = actions.BeginScanStep(r, scan.ID, models.ScanStatusReading)
	if err != nil {
		run.Finish()
		return Busy()
	}
	r.Background(func(ctx context.Context) error {
		return actions.ReadScan(ctx, run, scan)
	})
	return Render(r, scan)
}

func Destroy(r *web.Request) *web.Response {
	scan, err := model.FromRoute[models.Scan](r)
	if err != nil {
		return web.Fail(err)
	}
	if scan.Status == models.ScanStatusSaving {
		return Busy()
	}
	// Wait for the work to stop, so it can't write files after they're deleted.
	if done := services.From(r).ScanRuns.Cancel(scan.ID); done != nil {
		select {
		case <-done:
		case <-time.After(15 * time.Second):
		}
	}
	if err := actions.DeleteScan(r, scan.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Document(r *web.Request) *web.Response {
	scan, err := model.FromRoute[models.Scan](r)
	if err != nil {
		return web.Fail(err)
	}
	if scan.Status != models.ScanStatusReady {
		return web.Abort(http.StatusNotFound)
	}
	return web.File(actions.ScanDocumentPath(scan.ID)).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Cache-Control", "private, no-store")
}

func Busy() *web.Response {
	return web.JSON(map[string]any{
		"error": scanError{Code: scanner.Busy, Message: scanner.Busy.Message()},
	}).WithStatus(http.StatusConflict)
}

func Render(r *web.Request, scan models.Scan) *web.Response {
	pages, err := actions.ScanPages(r, scan.ID)
	if err != nil {
		return web.Fail(err)
	}
	response := scanResponse{Scan: scan, Pages: pages}
	if pages == nil {
		response.Pages = []models.ScanPage{}
	}
	if scan.ErrorCode != nil {
		code := scanner.Code(*scan.ErrorCode)
		response.Error = &scanError{Code: code, Message: code.Message()}
	}
	if scan.Status == models.ScanStatusReady && scan.SuggestionsJSON != nil {
		if err := json.Unmarshal([]byte(*scan.SuggestionsJSON), &response.Suggestions); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(response).WithHeader("Cache-Control", "private, no-store")
}
