package search

import (
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SearchFilters struct {
	Query         string `json:"q"`
	ProfileID     *int64 `json:"profile_id"`
	CategoryID    *int64 `json:"category_id"`
	TagID         *int64 `json:"tag_id"`
	InvoiceStatus string `json:"invoice_status"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[SearchFilters]()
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

	var matchedIDs []int64
	hasQuery := strings.TrimSpace(filters.Query) != ""
	if hasQuery {
		matchedIDs, err = actions.SearchEntityIDs(r, filters.Query)
		if err != nil {
			return web.Fail(err)
		}
	}

	var candidates []models.DocumentEntity
	if hasQuery {
		if len(matchedIDs) > 0 {
			candidates, err = model.Query[models.DocumentEntity]().
				WhereIn("id", matchedIDs).
				With("primary_profile", "secondary_profiles", "category", "tags", "versions", "versions.tags").
				Get(r)
			if err != nil {
				return web.Fail(err)
			}
		}
	} else {
		candidates, err = model.Query[models.DocumentEntity]().
			With("primary_profile", "secondary_profiles", "category", "tags", "versions", "versions.tags").
			OrderByDesc("updated_at").
			Limit(100).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	var allowedCategoryIDs []int64
	if filters.CategoryID != nil {
		allowedCategoryIDs = models.CategoryDescendantIDs(*filters.CategoryID, allCategories)
	}

	results := make([]models.DocumentEntity, 0, len(candidates))
	for _, e := range candidates {
		if filters.ProfileID != nil && !matchesProfile(e, *filters.ProfileID) {
			continue
		}
		if len(allowedCategoryIDs) > 0 {
			if e.CategoryID == nil || !slices.Contains(allowedCategoryIDs, *e.CategoryID) {
				continue
			}
		}
		if filters.TagID != nil && !matchesTag(e, *filters.TagID) {
			continue
		}
		if filters.InvoiceStatus != "" && !matchesInvoiceStatus(e, filters.InvoiceStatus) {
			continue
		}
		results = append(results, e)
	}

	if hasQuery && len(matchedIDs) > 0 {
		rank := make(map[int64]int, len(matchedIDs))
		for i, id := range matchedIDs {
			rank[id] = i
		}
		slices.SortFunc(results, func(a, b models.DocumentEntity) int {
			return rank[a.ID] - rank[b.ID]
		})
	}

	allProfiles, err := model.Query[models.Profile]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allTags, err := model.Query[models.Tag]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	models.OmitOCRText(results)
	return inertia.Render("Search/Index", inertia.Props{
		"filters":    filters,
		"results":    results,
		"profiles":   allProfiles,
		"categories": allCategories,
		"tags":       allTags,
	})
}

func matchesProfile(e models.DocumentEntity, profileID int64) bool {
	if e.PrimaryProfileID == profileID {
		return true
	}
	for _, p := range e.SecondaryProfiles {
		if p.ID == profileID {
			return true
		}
	}
	return false
}

func matchesTag(e models.DocumentEntity, tagID int64) bool {
	for _, t := range e.Tags {
		if t.ID == tagID {
			return true
		}
	}
	for _, v := range e.Versions {
		for _, t := range v.Tags {
			if t.ID == tagID {
				return true
			}
		}
	}
	return false
}

func matchesInvoiceStatus(e models.DocumentEntity, status string) bool {
	for _, v := range e.Versions {
		if v.InvoiceStatus != nil && *v.InvoiceStatus == status {
			return true
		}
	}
	return false
}
