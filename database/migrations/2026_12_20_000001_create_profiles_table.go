package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProfilesTable(ctx context.Context) error {
	return schema.Create(ctx, "profiles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("type").Default("person")
		table.String("color").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("type")
	})
}
