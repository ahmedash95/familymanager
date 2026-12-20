package categories

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CategoryForm struct {
	Name         string  `json:"name"`
	ParentID     *int64  `json:"parent_id"`
	ProfileTypes *string `json:"profile_types"`
	SortOrder    int64   `json:"sort_order"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.ParentID, model.Exists[models.Category]()),
	)
}

type CategoryWithCount struct {
	models.Category
	EntityCount int64 `json:"entity_count"`
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type countRow struct {
		CategoryID int64 `db:"category_id"`
		Total      int64 `db:"total"`
	}
	rows, err := db.Select[countRow](r, `
		SELECT category_id, COUNT(*) AS total
		FROM document_entities
		WHERE category_id IS NOT NULL
		GROUP BY category_id
	`)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[int64]int64{}
	for _, row := range rows {
		counts[row.CategoryID] = row.Total
	}

	items := make([]CategoryWithCount, 0, len(categories))
	for _, c := range categories {
		items = append(items, CategoryWithCount{
			Category:    c,
			EntityCount: counts[c.ID],
		})
	}

	return inertia.Render("Categories/Index", inertia.Props{
		"categories": items,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	cat := models.Category{
		Name:         strings.TrimSpace(form.Name),
		Slug:         models.Slugify(form.Name),
		ParentID:     form.ParentID,
		ProfileTypes: normalizeProfileTypes(form.ProfileTypes),
		SortOrder:    form.SortOrder,
	}
	if err := model.Create(r, &cat); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category created.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	cat, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ParentID != nil && *form.ParentID == cat.ID {
		return web.Invalid("parent_id", "A category cannot be its own parent.")
	}

	cat.Name = strings.TrimSpace(form.Name)
	cat.Slug = models.Slugify(form.Name)
	cat.ParentID = form.ParentID
	cat.ProfileTypes = normalizeProfileTypes(form.ProfileTypes)
	cat.SortOrder = form.SortOrder

	if err := model.Save(r, &cat); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	cat, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &cat); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category deleted.")
	return web.Back()
}

func normalizeProfileTypes(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
