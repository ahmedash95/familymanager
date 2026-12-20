package scanpages

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/scans"
	"app/models"
	"app/scanner"
	"app/services"
)

type StorePageForm struct {
	Source        string `json:"source"`
	ReplacePageID *int64 `json:"replace_page_id"`
}

func (f *StorePageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Source, rule.Required, rule.In(scanner.SourceFlatbed, scanner.SourceFeeder)),
	)
}

// Store scans more pages into an existing scan, or scans one of its pages again.
func Store(r *web.Request) *web.Response {
	scan, err := model.FromRoute[models.Scan](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StorePageForm]()
	if err != nil {
		return web.Fail(err)
	}

	var replace *models.ScanPage
	if form.ReplacePageID != nil {
		page, err := model.Query[models.ScanPage]().WhereEq("scan_id", scan.ID).WhereEq("id", *form.ReplacePageID).First(r)
		if err != nil {
			return web.Fail(err)
		}
		replace = &page
	}

	run, ok := services.From(r).ScanRuns.Start(scan.ID, true)
	if !ok {
		return scans.Busy()
	}
	scan, err = actions.BeginScanStep(r, scan.ID, models.ScanStatusConnecting)
	if err != nil {
		run.Finish()
		return scans.Busy()
	}
	scan.Source = form.Source
	if err := model.Save(r, &scan); err != nil {
		run.Finish()
		return web.Fail(err)
	}
	r.Background(func(ctx context.Context) error {
		return actions.RunScan(ctx, run, scan, replace)
	})
	return scans.Render(r, scan)
}

func Show(r *web.Request) *web.Response {
	page, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.File(actions.ScanPagePath(page)).
		WithHeader("Content-Type", "image/jpeg").
		WithHeader("Cache-Control", "private, no-store")
}

func Destroy(r *web.Request) *web.Response {
	scan, err := model.FromRoute[models.Scan](r)
	if err != nil {
		return web.Fail(err)
	}
	if scan.Status != models.ScanStatusReview {
		return scans.Busy()
	}
	page, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteScanPage(r, page); err != nil {
		return web.Fail(err)
	}
	return scans.Render(r, scan)
}

func find(r *web.Request) (models.ScanPage, error) {
	scan, err := model.FromRoute[models.Scan](r)
	if err != nil {
		return models.ScanPage{}, err
	}
	id, err := r.PathInt("scan_page")
	if err != nil {
		return models.ScanPage{}, err
	}
	return model.Query[models.ScanPage]().WhereEq("scan_id", scan.ID).WhereEq("id", id).First(r)
}
