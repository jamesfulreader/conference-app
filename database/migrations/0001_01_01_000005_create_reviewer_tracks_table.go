package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReviewerTracksTable(ctx context.Context) error {
	return schema.Create(ctx, "reviewer_tracks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("track_id").Constrained().CascadeOnDelete()
		table.Unique("user_id", "track_id")
		table.Timestamps()
	})
}
