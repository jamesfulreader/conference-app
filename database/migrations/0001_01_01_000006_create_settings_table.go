package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("submission_deadline").Nullable()
		table.Integer("review_window_days").Default(21)
		table.Integer("max_pdf_mb").Default(10)
		table.Timestamps()
	})
}
