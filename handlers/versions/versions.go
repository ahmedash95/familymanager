package versions

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type StoreVersionForm struct {
	File              *web.Upload `json:"file"`
	ScanID            *int64      `json:"scan_id"`
	Label             *string     `json:"label"`
	Status            string      `json:"status"`
	IsCompanion       bool        `json:"is_companion"`
	SupersedePrevious bool        `json:"supersede_previous"`
	IssuedOn          *string     `json:"issued_on"`
	ExpiresOn         *string     `json:"expires_on"`
	Notes             *string     `json:"notes"`
	TagIDs            []int64     `json:"tag_ids"`
	InvoiceVendor     *string     `json:"invoice_vendor"`
	InvoiceNumber     *string     `json:"invoice_number"`
	InvoiceDate       *string     `json:"invoice_date"`
	InvoiceDueDate    *string     `json:"invoice_due_date"`
	InvoiceAmount     *string     `json:"invoice_amount"`
	InvoiceCurrency   *string     `json:"invoice_currency"`
	InvoiceStatus     *string     `json:"invoice_status"`
}

type UpdateVersionForm struct {
	Label           *string `json:"label"`
	Status          string  `json:"status"`
	IsCompanion     bool    `json:"is_companion"`
	IssuedOn        *string `json:"issued_on"`
	ExpiresOn       *string `json:"expires_on"`
	Notes           *string `json:"notes"`
	TagIDs          []int64 `json:"tag_ids"`
	InvoiceVendor   *string `json:"invoice_vendor"`
	InvoiceNumber   *string `json:"invoice_number"`
	InvoiceDate     *string `json:"invoice_date"`
	InvoiceDueDate  *string `json:"invoice_due_date"`
	InvoiceAmount   *string `json:"invoice_amount"`
	InvoiceCurrency *string `json:"invoice_currency"`
	InvoiceStatus   *string `json:"invoice_status"`
}

func (f *UpdateVersionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(
			models.VersionStatusCurrent,
			models.VersionStatusExpired,
			models.VersionStatusSuperseded,
			models.VersionStatusArchived,
		)),
	)
}

func Store(r *web.Request) *web.Response {
	entity, err := model.FromRoute[models.DocumentEntity](r)
	if err != nil {
		return web.Fail(err)
	}

	var form StoreVersionForm
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	file, err := actions.ReceiveFile(r, form.File, form.ScanID)
	if errors.Is(err, actions.ErrScanNotReady) {
		return web.Invalid("scan_id", "This scan is no longer available. Please scan the document again.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if file == nil {
		return web.Invalid("file", "Choose a file to upload.")
	}
	saved := false
	defer func() {
		if !saved {
			file.Release(r)
		}
	}()

	relPath, err := actions.BuildStorageRelPath(r, &entity, file.Name)
	if err != nil {
		return web.Fail(err)
	}
	size, err := file.SaveTo(relPath)
	if err != nil {
		return web.Fail(err)
	}

	status := strings.TrimSpace(form.Status)
	if status == "" {
		status = models.VersionStatusCurrent
	}

	if status == models.VersionStatusCurrent && !form.IsCompanion && form.SupersedePrevious {
		_, err := db.Exec(r, `
			UPDATE document_versions
			SET status = ?
			WHERE document_entity_id = ? AND status = ? AND is_companion = 0
		`, models.VersionStatusSuperseded, entity.ID, models.VersionStatusCurrent)
		if err != nil {
			_ = actions.DeleteDocumentFile(relPath)
			return web.Fail(err)
		}
	}

	version := models.DocumentVersion{
		DocumentEntityID: entity.ID,
		Label:            trimPtr(form.Label),
		Status:           status,
		IsCompanion:      form.IsCompanion,
		OriginalFilename: file.Name,
		StoragePath:      relPath,
		MimeType:         file.MimeType,
		FileSize:         size,
		IssuedOn:         trimPtr(form.IssuedOn),
		ExpiresOn:        trimPtr(form.ExpiresOn),
		Notes:            trimPtr(form.Notes),
		OCRStatus:        file.OCRStatus(),
		OCRText:          file.OCRText,
		InvoiceVendor:    trimPtr(form.InvoiceVendor),
		InvoiceNumber:    trimPtr(form.InvoiceNumber),
		InvoiceDate:      trimPtr(form.InvoiceDate),
		InvoiceDueDate:   trimPtr(form.InvoiceDueDate),
		InvoiceAmount:    trimPtr(form.InvoiceAmount),
		InvoiceCurrency:  trimPtr(form.InvoiceCurrency),
		InvoiceStatus:    trimPtr(form.InvoiceStatus),
	}
	if err := model.Create(r, &version); err != nil {
		_ = actions.DeleteDocumentFile(relPath)
		return web.Fail(err)
	}
	saved = true
	if err := file.Done(r); err != nil {
		r.Report(err)
	}

	if len(form.TagIDs) > 0 {
		if _, err := model.Sync(r, &version, "tags", form.TagIDs); err != nil {
			return web.Fail(err)
		}
	}

	if _, err := queue.Dispatch(r, jobs.ProcessDocumentOCR{VersionID: version.ID}); err != nil {
		return web.Fail(err)
	}

	if err := actions.ReindexEntity(r, entity.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Version uploaded.")
	return web.RedirectRoute("documents.show", &entity)
}

func Update(r *web.Request) *web.Response {
	version, err := model.FromRoute[models.DocumentVersion](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateVersionForm]()
	if err != nil {
		return web.Fail(err)
	}

	version.Label = trimPtr(form.Label)
	version.Status = form.Status
	version.IsCompanion = form.IsCompanion
	version.IssuedOn = trimPtr(form.IssuedOn)
	version.ExpiresOn = trimPtr(form.ExpiresOn)
	version.Notes = trimPtr(form.Notes)
	version.InvoiceVendor = trimPtr(form.InvoiceVendor)
	version.InvoiceNumber = trimPtr(form.InvoiceNumber)
	version.InvoiceDate = trimPtr(form.InvoiceDate)
	version.InvoiceDueDate = trimPtr(form.InvoiceDueDate)
	version.InvoiceAmount = trimPtr(form.InvoiceAmount)
	version.InvoiceCurrency = trimPtr(form.InvoiceCurrency)
	version.InvoiceStatus = trimPtr(form.InvoiceStatus)

	if err := model.Save(r, &version); err != nil {
		return web.Fail(err)
	}

	if _, err := model.Sync(r, &version, "tags", form.TagIDs); err != nil {
		return web.Fail(err)
	}

	if err := actions.ReindexEntity(r, version.DocumentEntityID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Version updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	version, err := model.FromRoute[models.DocumentVersion](r)
	if err != nil {
		return web.Fail(err)
	}

	entityID := version.DocumentEntityID
	storagePath := version.StoragePath

	if err := model.Delete(r, &version); err != nil {
		return web.Fail(err)
	}

	_ = actions.DeleteDocumentFile(storagePath)
	_ = actions.ReindexEntity(r, entityID)

	inertia.Flash(r, "toast", "Version deleted.")
	return web.Back()
}

func Show(r *web.Request) *web.Response {
	version, err := model.FromRoute[models.DocumentVersion](r)
	if err != nil {
		return web.Fail(err)
	}

	fullPath := actions.ResolveDocumentPath(version.StoragePath)
	if fullPath == "" {
		return web.Abort(http.StatusNotFound)
	}
	resp := web.File(fullPath)
	if version.MimeType != "" {
		resp = resp.WithHeader("Content-Type", version.MimeType)
	}
	return resp
}

func Download(r *web.Request) *web.Response {
	version, err := model.FromRoute[models.DocumentVersion](r)
	if err != nil {
		return web.Fail(err)
	}

	fullPath := actions.ResolveDocumentPath(version.StoragePath)
	return web.Download(fullPath, version.OriginalFilename)
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
