package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createScanTables(ctx context.Context) error {
	if err := schema.Create(ctx, "scanner_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("url")
		table.String("source").Default("flatbed")
		table.String("color_mode").Default("color")
		table.Integer("resolution").Default(300)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "scans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("profile_id").Nullable().References("profiles").CascadeOnDelete()
		table.ForeignID("document_entity_id").Nullable().References("document_entities").CascadeOnDelete()
		table.String("status")
		table.String("source")
		table.String("color_mode")
		table.Integer("resolution")
		table.String("error_code").Nullable()
		table.String("progress").Nullable()
		table.Text("ocr_text").Nullable()
		table.Text("suggestions_json").Nullable()
		table.Text("notice").Nullable()
		table.Timestamps()

		table.Index("created_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "scan_pages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("scan_id").References("scans").CascadeOnDelete()
		table.Integer("position")
		table.String("filename")
		table.Timestamps()

		table.Index("scan_id", "position")
	})
}
