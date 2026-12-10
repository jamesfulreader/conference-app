package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleAndAffiliationToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("author")
		table.String("affiliation").Nullable()
	})
}
