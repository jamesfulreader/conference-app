package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaperAuthorsTable(ctx context.Context) error {
	return schema.Create(ctx, "paper_authors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("paper_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("email")
		table.String("affiliation").Nullable()
		table.Boolean("is_corresponding").Default(false)
		table.Integer("position").Default(1)
		table.Timestamps()
	})
}
