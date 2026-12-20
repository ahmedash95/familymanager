package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createDocumentSearchFTS(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		CREATE VIRTUAL TABLE IF NOT EXISTS document_search_fts USING fts5(
			entity_id UNINDEXED,
			title,
			description,
			profile_names,
			category_path,
			tag_names,
			version_labels,
			ocr_text,
			invoice_vendor
		)
	`)
	return err
}
