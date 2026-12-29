package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaperStatusEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "paper_status_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("paper_id").Constrained().CascadeOnDelete()
		table.BigInteger("actor_id").Nullable()
		table.String("from_status").Nullable()
		table.String("to_status")
		table.Text("note").Nullable()
		table.Timestamp("created_at").Nullable()

		table.Index("paper_id", "id")
	})
}
