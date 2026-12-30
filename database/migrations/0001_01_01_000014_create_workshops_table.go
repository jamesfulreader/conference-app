package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkshopsTable(ctx context.Context) error {
	return schema.Create(ctx, "workshops", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("proposer_id").References("users")
		table.String("title")
		table.Text("description").Nullable()
		table.Integer("capacity").Default(20)
		table.String("status").Default("proposed")
		table.Timestamps()

		table.Index("proposer_id")
		table.Index("status")
	})
}
