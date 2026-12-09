package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStoreTables(ctx context.Context) error {
	if err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("category")
		table.String("color_name").Default("")
		table.Text("description").Default("")
		table.String("fit").Default("")
		table.String("material").Default("")
		table.BigInteger("price_kobo")
		table.String("front_image")
		table.String("back_image").Default("")
		table.String("side_image").Default("")
		table.Boolean("featured").Default(false)
		table.Integer("sort").Default(0)
		table.Timestamps()
		table.Index("category", "featured")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "variants", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("size")
		table.Integer("stock").Default(0)
		table.Timestamps()
		table.Unique("product_id", "size")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("reference").Unique()
		table.String("status").Default("pending")
		table.String("name")
		table.String("phone")
		table.String("email")
		table.String("address")
		table.String("state")
		table.String("city")
		table.BigInteger("subtotal_kobo")
		table.BigInteger("discount_kobo").Default(0)
		table.BigInteger("shipping_kobo").Default(0)
		table.BigInteger("total_kobo")
		table.String("discount_code").Default("")
		table.String("paystack_status").Default("")
		table.Timestamps()
		table.Index("status")
		table.Index("email")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.BigInteger("product_id")
		table.String("name")
		table.String("size")
		table.Integer("quantity")
		table.BigInteger("unit_price_kobo")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("shipping_kobo").Default(0)
		table.BigInteger("free_delivery_over_kobo").Default(0)
		table.String("discount_code").Default("")
		table.Integer("discount_percent").Default(0)
		table.String("letter_kicker").Default("")
		table.String("letter_word").Default("")
		table.String("letter_sub").Default("")
		table.String("letter_image").Default("")
		table.String("studio_address").Default("")
		table.String("studio_hours").Default("")
		table.String("social_instagram").Default("")
		table.String("social_email").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "looks", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.ForeignID("product_id").Nullable().Constrained().NullOnDelete()
		table.String("image")
		table.String("cutout").Default("")
		table.Integer("sort").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "subscribers", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Unique()
		table.Timestamps()
	})
}
