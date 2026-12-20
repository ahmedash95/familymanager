package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("categories").NullOnDelete()
		table.String("name")
		table.String("slug")
		table.String("profile_types").Nullable()
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("parent_id", "sort_order")
	})
}
