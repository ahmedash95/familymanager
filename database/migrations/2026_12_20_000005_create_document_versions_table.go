package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentVersionsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "document_versions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_entity_id").References("document_entities").CascadeOnDelete()
		table.String("label").Nullable()
		table.String("status").Default("current")
		table.Boolean("is_companion").Default(false)
		table.String("original_filename")
		table.String("storage_path")
		table.String("mime_type").Default("application/octet-stream")
		table.BigInteger("file_size").Default(0)
		table.String("issued_on").Nullable()
		table.String("expires_on").Nullable()
		table.Text("notes").Nullable()
		table.String("ocr_status").Default("pending")
		table.Text("ocr_text").Nullable()
		table.String("invoice_vendor").Nullable()
		table.String("invoice_number").Nullable()
		table.String("invoice_date").Nullable()
		table.String("invoice_due_date").Nullable()
		table.String("invoice_amount").Nullable()
		table.String("invoice_currency").Nullable()
		table.String("invoice_status").Nullable()
		table.Timestamps()

		table.Index("document_entity_id", "status")
		table.Index("expires_on")
		table.Index("invoice_status")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "document_version_tag", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_version_id").References("document_versions").CascadeOnDelete()
		table.ForeignID("tag_id").References("tags").CascadeOnDelete()

		table.Unique("document_version_id", "tag_id")
	})
}
