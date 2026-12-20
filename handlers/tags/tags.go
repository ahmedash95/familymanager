package tags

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

type TagForm struct {
	Name  string  `json:"name"`
	Color *string `json:"color"`
}

func (f *TagForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

type TagSummary struct {
	models.Tag
	EntityCount int64 `json:"entity_count"`
}

func Index(r *web.Request) *web.Response {
	tags, err := model.Query[models.Tag]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type countRow struct {
		TagID int64 `db:"tag_id"`
		Total int64 `db:"total"`
	}
	rows, err := db.Select[countRow](r, `
		SELECT tag_id, COUNT(DISTINCT entity_id) AS total FROM (
			SELECT tag_id, document_entity_id AS entity_id FROM document_entity_tag
			UNION
			SELECT vt.tag_id, dv.document_entity_id AS entity_id
			FROM document_version_tag vt
			JOIN document_versions dv ON dv.id = vt.document_version_id
		)
		GROUP BY tag_id
	`)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[int64]int64{}
	for _, row := range rows {
		counts[row.TagID] = row.Total
	}

	items := make([]TagSummary, 0, len(tags))
	for _, t := range tags {
		items = append(items, TagSummary{
			Tag:         t,
			EntityCount: counts[t.ID],
		})
	}

	return inertia.Render("Tags/Index", inertia.Props{
		"tags": items,
	})
}

func Show(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}

	entityIDs, err := db.Select[int64](r, `
		SELECT DISTINCT entity_id FROM (
			SELECT document_entity_id AS entity_id FROM document_entity_tag WHERE tag_id = ?
			UNION
			SELECT dv.document_entity_id AS entity_id
			FROM document_version_tag vt
			JOIN document_versions dv ON dv.id = vt.document_version_id
			WHERE vt.tag_id = ?
		)
	`, tag.ID, tag.ID)
	if err != nil {
		return web.Fail(err)
	}

	var entities []models.DocumentEntity
	if len(entityIDs) > 0 {
		entities, err = model.Query[models.DocumentEntity]().
			WhereIn("id", entityIDs).
			With("primary_profile", "secondary_profiles", "category", "tags", "versions", "versions.tags").
			OrderByDesc("is_pinned").
			OrderByDesc("updated_at").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	models.OmitOCRText(entities)
	return inertia.Render("Tags/Show", inertia.Props{
		"tag":      tag,
		"entities": entities,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TagForm]()
	if err != nil {
		return web.Fail(err)
	}

	slug := models.Slugify(form.Name)
	existing, err := model.Query[models.Tag]().WhereEq("slug", slug).First(r)
	if err == nil && existing.ID > 0 {
		return web.Invalid("name", "A tag with this name already exists.")
	}

	tag := models.Tag{
		Name:  strings.TrimSpace(form.Name),
		Slug:  slug,
		Color: form.Color,
	}
	if err := model.Create(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tag created.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TagForm]()
	if err != nil {
		return web.Fail(err)
	}

	tag.Name = strings.TrimSpace(form.Name)
	tag.Slug = models.Slugify(form.Name)
	tag.Color = form.Color

	if err := model.Save(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tag updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tag deleted.")
	return web.RedirectRoute("tags.index")
}
