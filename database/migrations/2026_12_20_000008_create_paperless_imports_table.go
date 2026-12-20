package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaperlessImportsTable(ctx context.Context) error {
	return schema.Create(ctx, "paperless_imports", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("paperless_id").Unique()
		table.ForeignID("document_entity_id").Nullable().References("document_entities").NullOnDelete()
		table.String("checksum")
		table.Timestamps()
	})
}
