package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/scanner"
)

const (
	ScanLifetime = 24 * time.Hour

	scanDocumentName = "document.pdf"
	busyAttempts     = 6
)

var (
	ErrScanNotReady = errors.New("scan is not ready to be saved")
	errScanStopped  = errors.New("scan was cancelled")
)

// ScansRoot sits inside the documents folder so unsaved scans survive a container
// being replaced. A profile's folder can't collide with it: slugs never start with a dot.
func ScansRoot() string {
	return filepath.Join(DocumentsRoot(), ".scans")
}

func scanDir(scanID int64) string {
	return filepath.Join(ScansRoot(), strconv.FormatInt(scanID, 10))
}

func ScanPagePath(page models.ScanPage) string {
	return filepath.Join(scanDir(page.ScanID), filepath.Base(page.Filename))
}

func ScanDocumentPath(scanID int64) string {
	return filepath.Join(scanDir(scanID), scanDocumentName)
}

func CreateScan(ctx context.Context, scan *models.Scan) error {
	if err := model.Create(ctx, scan); err != nil {
		return err
	}
	if err := os.RemoveAll(scanDir(scan.ID)); err != nil {
		return err
	}
	return os.MkdirAll(scanDir(scan.ID), 0o700)
}

func DeleteScan(ctx context.Context, scanID int64) error {
	if _, err := db.Exec(ctx, "DELETE FROM scans WHERE id = ?", scanID); err != nil {
		return err
	}
	return os.RemoveAll(scanDir(scanID))
}

func ScanPages(ctx context.Context, scanID int64) ([]models.ScanPage, error) {
	return model.Query[models.ScanPage]().WhereEq("scan_id", scanID).OrderBy("position").OrderBy("id").Get(ctx)
}

func DeleteScanPage(ctx context.Context, page models.ScanPage) error {
	if err := model.Delete(ctx, &page); err != nil {
		return err
	}
	if err := os.Remove(ScanPagePath(page)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// RunScan fetches pages from the printer. The first page takes the place of replace,
// when given; the rest are added at the end.
func RunScan(ctx context.Context, run *scanner.Run, scan models.Scan, replace *models.ScanPage) error {
	defer run.Finish()
	ctx, cancel := run.Context(ctx)
	defer cancel()

	err := scanPages(ctx, scan, replace)
	if run.Cancelled() {
		return nil
	}
	return finishScan(ctx, scan.ID, models.ScanStatusReview, err)
}

func scanPages(ctx context.Context, scan models.Scan, replace *models.ScanPage) error {
	settings, err := LoadScannerSettings(ctx)
	if err != nil {
		return err
	}
	client, err := scanner.New(settings.URL)
	if err != nil {
		return err
	}
	if err := waitUntilReady(ctx, client, scan.Source); err != nil {
		return err
	}
	if err := setScanStatus(ctx, scan.ID, models.ScanStatusScanning, ""); err != nil {
		return err
	}

	options := scanner.Options{Source: scan.Source, ColorMode: scan.ColorMode, Resolution: scan.Resolution}
	return client.Scan(ctx, options, func(data []byte) error {
		err := addScanPage(ctx, scan.ID, data, replace)
		replace = nil
		return err
	})
}

// waitUntilReady gives the printer a few seconds to finish returning from the page before.
func waitUntilReady(ctx context.Context, client *scanner.Client, source string) error {
	for attempt := 1; ; attempt++ {
		err := client.Ready(ctx, source)
		if scanner.CodeOf(err) != scanner.Busy || attempt == busyAttempts {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(scanner.RetryDelay):
		}
	}
}

func addScanPage(ctx context.Context, scanID int64, data []byte, replace *models.ScanPage) error {
	if ctx.Err() != nil {
		return errScanStopped
	}
	if config, err := jpeg.DecodeConfig(bytes.NewReader(data)); err != nil || config.Width == 0 || config.Height == 0 {
		return &scanner.Error{Code: scanner.Rejected, Err: errors.New("printer sent an unreadable page")}
	}

	filename := fmt.Sprintf("page-%d.jpg", time.Now().UnixNano())
	if err := os.WriteFile(filepath.Join(scanDir(scanID), filename), data, 0o600); err != nil {
		return fmt.Errorf("save scanned page: %w", err)
	}

	if replace != nil {
		old := ScanPagePath(*replace)
		replace.Filename = filename
		if err := model.Save(ctx, replace); err != nil {
			return err
		}
		_ = os.Remove(old)
		return nil
	}

	pages, err := ScanPages(ctx, scanID)
	if err != nil {
		return err
	}
	position := int64(1)
	if len(pages) > 0 {
		position = pages[len(pages)-1].Position + 1
	}
	return model.Create(ctx, &models.ScanPage{ScanID: scanID, Position: position, Filename: filename})
}

// ReadScan turns the pages into one searchable PDF and asks the model for form values.
// Only the first part can fail the scan; without suggestions the form still opens.
func ReadScan(ctx context.Context, run *scanner.Run, scan models.Scan) error {
	defer run.Finish()
	ctx, cancel := run.Context(ctx)
	defer cancel()

	err := readScan(ctx, scan)
	if run.Cancelled() {
		return nil
	}
	if err != nil {
		return finishScan(ctx, scan.ID, models.ScanStatusReview, err)
	}
	return finishScan(ctx, scan.ID, models.ScanStatusReady, nil)
}

func readScan(ctx context.Context, scan models.Scan) error {
	pages, err := ScanPages(ctx, scan.ID)
	if err != nil {
		return err
	}
	files := make([]string, 0, len(pages))
	for _, page := range pages {
		files = append(files, ScanPagePath(page))
	}

	text, err := BuildSearchablePDF(ctx, files, ScanDocumentPath(scan.ID), func(page int) error {
		return setScanStatus(ctx, scan.ID, models.ScanStatusReading, fmt.Sprintf("Page %d of %d", page, len(files)))
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "UPDATE scans SET ocr_text = ? WHERE id = ?", text, scan.ID); err != nil {
		return err
	}
	if err := setScanStatus(ctx, scan.ID, models.ScanStatusSuggesting, ""); err != nil {
		return err
	}

	suggestions, notice := SuggestScanDetails(ctx, scan, text)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	encoded, err := json.Marshal(suggestions)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "UPDATE scans SET suggestions_json = ?, notice = ? WHERE id = ?", string(encoded), nullable(notice), scan.ID)
	return err
}

func setScanStatus(ctx context.Context, scanID int64, status, progress string) error {
	_, err := db.Exec(ctx, "UPDATE scans SET status = ?, progress = ?, error_code = NULL WHERE id = ?",
		status, nullable(progress), scanID)
	return err
}

// finishScan records how a step ended. A problem the user can act on isn't an app
// error, so only unexpected ones are returned to be reported.
func finishScan(ctx context.Context, scanID int64, status string, cause error) error {
	var code scanner.Code
	if cause != nil {
		code = scanner.CodeOf(cause)
		if ctx.Err() != nil {
			code = scanner.Interrupted
		}
	}

	_, err := db.Exec(context.WithoutCancel(ctx), "UPDATE scans SET status = ?, progress = NULL, error_code = ? WHERE id = ?",
		status, nullable(string(code)), scanID)
	if err != nil {
		return err
	}
	if code == scanner.Failed {
		return cause
	}
	if cause != nil {
		slog.WarnContext(ctx, "scan stopped", "scan", scanID, "reason", cause.Error())
	}
	return nil
}

// BeginScanStep moves a scan out of review. It fails when the scan is at another step.
func BeginScanStep(ctx context.Context, scanID int64, status string) (models.Scan, error) {
	result, err := db.Exec(ctx, "UPDATE scans SET status = ?, progress = NULL, error_code = NULL WHERE id = ? AND status = ?",
		status, scanID, models.ScanStatusReview)
	if err != nil {
		return models.Scan{}, err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return models.Scan{}, ErrScanNotReady
	}
	return model.Find[models.Scan](ctx, scanID)
}

// FindScan loads a scan and notices when the process working on it is gone.
func FindScan(ctx context.Context, runs *scanner.Runs, scanID int64) (models.Scan, error) {
	scan, err := model.Find[models.Scan](ctx, scanID)
	if err != nil || !scan.Working() || runs.Running(scanID) {
		return scan, err
	}
	// The run may have finished between the two checks, so look again before deciding.
	scan, err = model.Find[models.Scan](ctx, scanID)
	if err != nil || !scan.Working() || runs.Running(scanID) {
		return scan, err
	}
	if err := finishScan(ctx, scanID, models.ScanStatusReview, &scanner.Error{Code: scanner.Interrupted}); err != nil {
		return scan, err
	}
	return model.Find[models.Scan](ctx, scanID)
}

// ClaimScan reserves a finished scan for saving, so a double click can't save it twice.
func ClaimScan(ctx context.Context, scanID int64) (models.Scan, error) {
	result, err := db.Exec(ctx, "UPDATE scans SET status = ? WHERE id = ? AND status = ?",
		models.ScanStatusSaving, scanID, models.ScanStatusReady)
	if err != nil {
		return models.Scan{}, err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return models.Scan{}, ErrScanNotReady
	}
	return model.Find[models.Scan](ctx, scanID)
}

func ReleaseScan(ctx context.Context, scanID int64) {
	_, _ = db.Exec(context.WithoutCancel(ctx), "UPDATE scans SET status = ? WHERE id = ? AND status = ?",
		models.ScanStatusReady, scanID, models.ScanStatusSaving)
}

// PruneScans deletes scans nobody saved, and folders whose scan is gone.
func PruneScans(ctx context.Context) error {
	old, err := model.Query[models.Scan]().Where("created_at", "<", time.Now().UTC().Add(-ScanLifetime)).Get(ctx)
	if err != nil {
		return err
	}
	for _, scan := range old {
		if err := DeleteScan(ctx, scan.ID); err != nil {
			return err
		}
	}

	dirs, err := os.ReadDir(ScansRoot())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		id, err := strconv.ParseInt(dir.Name(), 10, 64)
		if err != nil {
			continue
		}
		if _, err := model.Find[models.Scan](ctx, id); db.IsNotFound(err) {
			if err := os.RemoveAll(scanDir(id)); err != nil {
				return err
			}
		}
	}
	return nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
