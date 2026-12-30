package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkshopEnrollmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "workshop_enrollments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workshop_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("workshop_id", "user_id")
		table.Index("user_id")
	})
}
