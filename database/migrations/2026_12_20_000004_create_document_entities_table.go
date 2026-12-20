package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentEntitiesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "document_entities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("primary_profile_id").References("profiles").CascadeOnDelete()
		table.ForeignID("category_id").Nullable().References("categories").NullOnDelete()
		table.String("title")
		table.String("slug")
		table.Text("description").Nullable()
		table.Boolean("is_pinned").Default(false)
		table.Timestamps()

		table.Index("primary_profile_id", "category_id")
		table.Index("is_pinned")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_entity_profile", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_entity_id").References("document_entities").CascadeOnDelete()
		table.ForeignID("profile_id").References("profiles").CascadeOnDelete()

		table.Unique("document_entity_id", "profile_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "document_entity_tag", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_entity_id").References("document_entities").CascadeOnDelete()
		table.ForeignID("tag_id").References("tags").CascadeOnDelete()

		table.Unique("document_entity_id", "tag_id")
	})
}
