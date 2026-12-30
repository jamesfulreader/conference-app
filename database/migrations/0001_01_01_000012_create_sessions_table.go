package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProgramSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "program_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("track_id").Constrained()
		table.ForeignID("venue_id").Nullable().Constrained()
		table.String("title")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Timestamps()

		table.Index("track_id")
		table.Index("starts_at")
	})
}
