package profiles

import (
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ProfileForm struct {
	Name  string  `json:"name"`
	Type  string  `json:"type"`
	Color *string `json:"color"`
	Notes *string `json:"notes"`
}

func (f *ProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Type, rule.Required, rule.In(models.ValidProfileTypes...)),
	)
}

type ShowFilters struct {
	CategoryID *int64 `json:"category"`
	TagSlug    string `json:"tag"`
}

type CategoryNode struct {
	models.Category
	EntityCount int64 `json:"entity_count"`
}

func Show(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.Profile](r)
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[ShowFilters]()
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

	entityIDs, err := db.Select[int64](r, `
		SELECT DISTINCT entity_id FROM (
			SELECT id AS entity_id FROM document_entities WHERE primary_profile_id = ?
			UNION
			SELECT document_entity_id AS entity_id FROM document_entity_profile WHERE profile_id = ?
		)
	`, profile.ID, profile.ID)
	if err != nil {
		return web.Fail(err)
	}

	var allProfileEntities []models.DocumentEntity
	if len(entityIDs) > 0 {
		allProfileEntities, err = model.Query[models.DocumentEntity]().
			WhereIn("id", entityIDs).
			With("primary_profile", "secondary_profiles", "category", "tags", "versions", "versions.tags").
			OrderByDesc("is_pinned").
			OrderByDesc("updated_at").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	catCounts := map[int64]int64{}
	for _, e := range allProfileEntities {
		if e.CategoryID != nil {
			catCounts[*e.CategoryID]++
		}
	}

	visibleCats := make([]CategoryNode, 0, len(allCategories))
	for _, c := range allCategories {
		if c.VisibleForProfileType(profile.Type) || catCounts[c.ID] > 0 {
			visibleCats = append(visibleCats, CategoryNode{
				Category:    c,
				EntityCount: catCounts[c.ID],
			})
		}
	}

	var allowedCategoryIDs []int64
	if filters.CategoryID != nil {
		allowedCategoryIDs = models.CategoryDescendantIDs(*filters.CategoryID, allCategories)
	}

	filtered := make([]models.DocumentEntity, 0, len(allProfileEntities))
	for _, e := range allProfileEntities {
		if len(allowedCategoryIDs) > 0 {
			if e.CategoryID == nil || !slices.Contains(allowedCategoryIDs, *e.CategoryID) {
				continue
			}
		}
		if filters.TagSlug != "" && !entityHasTagSlug(e, filters.TagSlug) {
			continue
		}
		filtered = append(filtered, e)
	}

	allProfiles, err := model.Query[models.Profile]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allTags, err := model.Query[models.Tag]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	models.OmitOCRText(filtered)
	return inertia.Render("Profiles/Show", inertia.Props{
		"profile":          profile,
		"categories":       visibleCats,
		"entities":         filtered,
		"totalCount":       len(allProfileEntities),
		"activeCategoryId": filters.CategoryID,
		"activeTagSlug":    filters.TagSlug,
		"allProfiles":      allProfiles,
		"allTags":          allTags,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	baseSlug := models.Slugify(form.Name)
	slug := baseSlug
	for i := 2; ; i++ {
		count, err := model.Query[models.Profile]().WhereEq("slug", slug).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if count == 0 {
			break
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, i)
	}

	profile := models.Profile{
		Name:  strings.TrimSpace(form.Name),
		Slug:  slug,
		Type:  form.Type,
		Color: form.Color,
		Notes: form.Notes,
	}
	if err := model.Create(r, &profile); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Profile created.")
	return web.RedirectRoute("profiles.show", &profile)
}

func Update(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.Profile](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	profile.Name = strings.TrimSpace(form.Name)
	profile.Type = form.Type
	profile.Color = form.Color
	profile.Notes = form.Notes

	if err := model.Save(r, &profile); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Profile updated.")
	return web.RedirectRoute("profiles.show", &profile)
}

func Destroy(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.Profile](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &profile); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Profile deleted.")
	return web.RedirectRoute("dashboard")
}

func entityHasTagSlug(e models.DocumentEntity, slug string) bool {
	for _, t := range e.Tags {
		if t.Slug == slug {
			return true
		}
	}
	for _, v := range e.Versions {
		for _, t := range v.Tags {
			if t.Slug == slug {
				return true
			}
		}
	}
	return false
}
