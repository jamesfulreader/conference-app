package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTracksTable(ctx context.Context) error {
	return schema.Create(ctx, "tracks", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Nullable()
		table.Timestamps()
	})
}
