package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVenuesTable(ctx context.Context) error {
	return schema.Create(ctx, "venues", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("capacity").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
