package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAccountColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("phone").Default("")
		table.String("address").Default("")
		table.String("state").Default("")
		table.String("city").Default("")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Index("user_id")
	})
}
