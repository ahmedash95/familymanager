package entities

import (
	"errors"
	"strings"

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

type StoreEntityForm struct {
	PrimaryProfileID    int64       `json:"primary_profile_id"`
	CategoryID          *int64      `json:"category_id"`
	Title               string      `json:"title"`
	Description         *string     `json:"description"`
	IsPinned            bool        `json:"is_pinned"`
	SecondaryProfileIDs []int64     `json:"secondary_profile_ids"`
	TagIDs              []int64     `json:"tag_ids"`
	File                *web.Upload `json:"file"`
	ScanID              *int64      `json:"scan_id"`
	VersionLabel        *string     `json:"version_label"`
	VersionStatus       string      `json:"version_status"`
	IsCompanion         bool        `json:"is_companion"`
	IssuedOn            *string     `json:"issued_on"`
	ExpiresOn           *string     `json:"expires_on"`
	VersionNotes        *string     `json:"version_notes"`
	InvoiceVendor       *string     `json:"invoice_vendor"`
	InvoiceNumber       *string     `json:"invoice_number"`
	InvoiceDate         *string     `json:"invoice_date"`
	InvoiceDueDate      *string     `json:"invoice_due_date"`
	InvoiceAmount       *string     `json:"invoice_amount"`
	InvoiceCurrency     *string     `json:"invoice_currency"`
	InvoiceStatus       *string     `json:"invoice_status"`
}

func (f *StoreEntityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PrimaryProfileID, rule.Required, model.Exists[models.Profile]()),
		rule.Field(&f.CategoryID, model.Exists[models.Category]()),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
	)
}

type UpdateEntityForm struct {
	PrimaryProfileID    int64   `json:"primary_profile_id"`
	CategoryID          *int64  `json:"category_id"`
	Title               string  `json:"title"`
	Description         *string `json:"description"`
	IsPinned            bool    `json:"is_pinned"`
	SecondaryProfileIDs []int64 `json:"secondary_profile_ids"`
	TagIDs              []int64 `json:"tag_ids"`
}

func (f *UpdateEntityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PrimaryProfileID, rule.Required, model.Exists[models.Profile]()),
		rule.Field(&f.CategoryID, model.Exists[models.Category]()),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
	)
}

func Show(r *web.Request) *web.Response {
	entity, err := model.FromRoute[models.DocumentEntity](r)
	if err != nil {
		return web.Fail(err)
	}

	entity, err = model.Query[models.DocumentEntity]().
		WhereEq("id", entity.ID).
		With("primary_profile", "secondary_profiles", "category", "tags", "versions", "versions.tags").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	allCategories, err := model.Query[models.Category]().
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byID := make(map[int64]models.Category, len(allCategories))
	for _, c := range allCategories {
		byID[c.ID] = c
	}
	categoryPath := models.CategoryPathNames(entity.CategoryID, byID)

	allProfiles, err := model.Query[models.Profile]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allTags, err := model.Query[models.Tag]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Entities/Show", inertia.Props{
		"entity":        entity,
		"categoryPath":  categoryPath,
		"allProfiles":   allProfiles,
		"allCategories": allCategories,
		"allTags":       allTags,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreEntityForm]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := actions.ReceiveFile(r, form.File, form.ScanID)
	if errors.Is(err, actions.ErrScanNotReady) {
		return web.Invalid("scan_id", "This scan is no longer available. Please scan the document again.")
	}
	if err != nil {
		return web.Fail(err)
	}

	entity := models.DocumentEntity{
		PrimaryProfileID: form.PrimaryProfileID,
		CategoryID:       form.CategoryID,
		Title:            strings.TrimSpace(form.Title),
		Slug:             models.Slugify(form.Title),
		Description:      trimPtr(form.Description),
		IsPinned:         form.IsPinned,
	}
	saved := false
	defer func() {
		if saved || !file.IsScan() {
			return
		}
		file.Release(r)
		if entity.ID != 0 {
			_ = model.Delete(r, &entity)
		}
	}()
	if err := model.Create(r, &entity); err != nil {
		return web.Fail(err)
	}

	secondary := filterOutID(form.SecondaryProfileIDs, entity.PrimaryProfileID)
	if len(secondary) > 0 {
		if _, err := model.Sync(r, &entity, "secondary_profiles", secondary); err != nil {
			return web.Fail(err)
		}
	}

	if len(form.TagIDs) > 0 {
		if _, err := model.Sync(r, &entity, "tags", form.TagIDs); err != nil {
			return web.Fail(err)
		}
	}

	if file != nil {
		relPath, err := actions.BuildStorageRelPath(r, &entity, file.Name)
		if err != nil {
			return web.Fail(err)
		}
		size, err := file.SaveTo(relPath)
		if err != nil {
			return web.Fail(err)
		}

		status := strings.TrimSpace(form.VersionStatus)
		if status == "" {
			status = models.VersionStatusCurrent
		}

		version := models.DocumentVersion{
			DocumentEntityID: entity.ID,
			Label:            trimPtr(form.VersionLabel),
			Status:           status,
			IsCompanion:      form.IsCompanion,
			OriginalFilename: file.Name,
			StoragePath:      relPath,
			MimeType:         file.MimeType,
			FileSize:         size,
			IssuedOn:         trimPtr(form.IssuedOn),
			ExpiresOn:        trimPtr(form.ExpiresOn),
			Notes:            trimPtr(form.VersionNotes),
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

		if _, err := queue.Dispatch(r, jobs.ProcessDocumentOCR{VersionID: version.ID}); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.ReindexEntity(r, entity.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Document created.")
	return web.RedirectRoute("documents.show", &entity)
}

func Update(r *web.Request) *web.Response {
	entity, err := model.FromRoute[models.DocumentEntity](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateEntityForm]()
	if err != nil {
		return web.Fail(err)
	}

	entity.PrimaryProfileID = form.PrimaryProfileID
	entity.CategoryID = form.CategoryID
	entity.Title = strings.TrimSpace(form.Title)
	entity.Slug = models.Slugify(form.Title)
	entity.Description = trimPtr(form.Description)
	entity.IsPinned = form.IsPinned

	if err := model.Save(r, &entity); err != nil {
		return web.Fail(err)
	}

	secondary := filterOutID(form.SecondaryProfileIDs, entity.PrimaryProfileID)
	if _, err := model.Sync(r, &entity, "secondary_profiles", secondary); err != nil {
		return web.Fail(err)
	}

	if _, err := model.Sync(r, &entity, "tags", form.TagIDs); err != nil {
		return web.Fail(err)
	}

	if err := actions.ReindexEntity(r, entity.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Document updated.")
	return web.RedirectRoute("documents.show", &entity)
}

func Destroy(r *web.Request) *web.Response {
	entity, err := model.FromRoute[models.DocumentEntity](r)
	if err != nil {
		return web.Fail(err)
	}

	profileID := entity.PrimaryProfileID
	versions, err := model.Query[models.DocumentVersion]().
		WhereEq("document_entity_id", entity.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &entity); err != nil {
		return web.Fail(err)
	}

	for _, v := range versions {
		_ = actions.DeleteDocumentFile(v.StoragePath)
	}
	_ = actions.RemoveEntityFromIndex(r, entity.ID)

	inertia.Flash(r, "toast", "Document deleted.")
	profile, err := model.Find[models.Profile](r, profileID)
	if err == nil {
		return web.RedirectRoute("profiles.show", &profile)
	}
	return web.RedirectRoute("dashboard")
}

func filterOutID(ids []int64, exclude int64) []int64 {
	out := make([]int64, 0, len(ids))
	seen := map[int64]bool{}
	for _, id := range ids {
		if id == exclude || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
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
