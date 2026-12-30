package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createScheduleEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "schedule_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("program_session_id").References("program_sessions").CascadeOnDelete()
		table.ForeignID("paper_id").Constrained().CascadeOnDelete()
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("program_session_id", "paper_id")
	})
}
