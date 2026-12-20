package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type ProfileCard struct {
	models.Profile
	EntityCount int64 `json:"entity_count"`
}

func Index(r *web.Request) *web.Response {
	profiles, err := model.Query[models.Profile]().
		OrderBy("type").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type countRow struct {
		ProfileID int64 `db:"profile_id"`
		Total     int64 `db:"total"`
	}
	countRows, err := db.Select[countRow](r, `
		SELECT profile_id, COUNT(DISTINCT entity_id) AS total FROM (
			SELECT primary_profile_id AS profile_id, id AS entity_id FROM document_entities
			UNION
			SELECT profile_id, document_entity_id AS entity_id FROM document_entity_profile
		)
		GROUP BY profile_id
	`)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[int64]int64{}
	for _, row := range countRows {
		counts[row.ProfileID] = row.Total
	}

	cards := make([]ProfileCard, 0, len(profiles))
	for _, p := range profiles {
		cards = append(cards, ProfileCard{
			Profile:     p,
			EntityCount: counts[p.ID],
		})
	}

	expiringVersions, err := model.Query[models.DocumentVersion]().
		WhereEq("status", models.VersionStatusCurrent).
		WhereNotNull("expires_on").
		Where("expires_on", "!=", "").
		With("entity", "entity.primary_profile").
		OrderBy("expires_on").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unpaidInvoices, err := model.Query[models.DocumentVersion]().
		WhereEq("invoice_status", models.InvoiceStatusUnpaid).
		With("entity", "entity.primary_profile").
		OrderBy("invoice_due_date").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recentEntities, err := model.Query[models.DocumentEntity]().
		With("primary_profile", "category", "tags", "versions").
		OrderByDesc("updated_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	totalEntities, err := model.Query[models.DocumentEntity]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	totalVersions, err := model.Query[models.DocumentVersion]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	totalUnpaid, err := model.Query[models.DocumentVersion]().
		WhereEq("invoice_status", models.InvoiceStatusUnpaid).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	models.OmitOCRText(recentEntities)
	return inertia.Render("Dashboard/Index", inertia.Props{
		"profiles":         cards,
		"expiringVersions": expiringVersions,
		"unpaidInvoices":   unpaidInvoices,
		"recentEntities":   recentEntities,
		"stats": map[string]int{
			"profiles":       len(profiles),
			"entities":       totalEntities,
			"versions":       totalVersions,
			"unpaidInvoices": totalUnpaid,
		},
	})
}
