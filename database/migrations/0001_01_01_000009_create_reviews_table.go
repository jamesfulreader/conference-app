package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReviewsTable(ctx context.Context) error {
	return schema.Create(ctx, "reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("paper_id").Constrained().CascadeOnDelete()
		table.ForeignID("reviewer_id").References("users").CascadeOnDelete()
		table.String("status").Default("assigned")
		table.Timestamp("due_at")
		table.Integer("originality_score").Nullable()
		table.Integer("technical_quality_score").Nullable()
		table.Integer("relevance_score").Nullable()
		table.Integer("presentation_score").Nullable()
		table.String("recommendation").Nullable()
		table.Text("comments_to_author").Nullable()
		table.Text("confidential_comments_to_editor").Nullable()
		table.Text("decline_reason").Nullable()
		table.Timestamp("submitted_at").Nullable()
		table.Timestamps()

		table.Unique("paper_id", "reviewer_id")
		table.Index("reviewer_id", "status")
		table.Index("paper_id", "status")
	})
}
