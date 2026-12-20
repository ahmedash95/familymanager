package actions

import (
	"context"
	"io"
	"os"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

// IncomingFile is a file about to become a document version: an upload or a scan.
type IncomingFile struct {
	Name     string
	MimeType string
	OCRText  *string
	scanID   int64
	open     func() (*os.File, error)
}

// ReceiveFile returns nil when the form has neither an upload nor a scan. A scan is
// claimed: call Release if it couldn't be saved, or Done once it was.
func ReceiveFile(ctx context.Context, upload *web.Upload, scanID *int64) (*IncomingFile, error) {
	if scanID != nil {
		scan, err := ClaimScan(ctx, *scanID)
		if err != nil {
			return nil, err
		}
		file := &IncomingFile{
			Name:     "Scan " + date.Now(ctx).Format("2006-01-02") + ".pdf",
			MimeType: "application/pdf",
			scanID:   scan.ID,
			open:     func() (*os.File, error) { return os.Open(ScanDocumentPath(scan.ID)) },
		}
		if scan.OCRText != nil && strings.TrimSpace(*scan.OCRText) != "" {
			file.OCRText = scan.OCRText
		}
		return file, nil
	}
	if upload == nil {
		return nil, nil
	}
	return &IncomingFile{Name: upload.Name, MimeType: upload.ContentType(), open: upload.Open}, nil
}

func (f *IncomingFile) IsScan() bool { return f != nil && f.scanID != 0 }

func (f *IncomingFile) OCRStatus() string {
	if f.OCRText != nil {
		return models.OCRStatusCompleted
	}
	return models.OCRStatusPending
}

// SaveTo copies the file into the document storage.
func (f *IncomingFile) SaveTo(relPath string) (int64, error) {
	src, err := f.open()
	if err != nil {
		return 0, err
	}
	defer src.Close()
	return SaveUploadedReader(relPath, io.Reader(src))
}

func (f *IncomingFile) Release(ctx context.Context) {
	if f.IsScan() {
		ReleaseScan(ctx, f.scanID)
	}
}

func (f *IncomingFile) Done(ctx context.Context) error {
	if f.IsScan() {
		return DeleteScan(ctx, f.scanID)
	}
	return nil
}
