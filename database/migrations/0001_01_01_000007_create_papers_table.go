package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPapersTable(ctx context.Context) error {
	return schema.Create(ctx, "papers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("track_id").Constrained()
		table.ForeignID("submitted_by").References("users").CascadeOnDelete()
		table.String("title")
		table.Text("abstract")
		table.String("keywords").Nullable()
		table.String("file_path")
		table.String("camera_ready_path").Nullable()
		table.String("status").Default("submitted")
		table.Text("decision_note").Nullable()
		table.Timestamp("submitted_at")
		table.Timestamps()

		table.Index("submitted_by")
		table.Index("track_id", "status")
	})
}
