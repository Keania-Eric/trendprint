package orders

import (
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/money"
)

// Page is the confirmation for one order.
type Page struct {
	BodyClass string
	Order     models.Order
	Items     []models.OrderItem
	Total     string
	Subtotal  string
	Discount  string
	Shipping  string
}

func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().WhereEq("reference", r.PathValue("order")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.OrderItem]().WhereEq("order_id", order.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Order " + order.Reference, Robots: "noindex, nofollow"})
	return web.View("orders.show", Page{
		BodyClass: "page",
		Order:     order,
		Items:     items,
		Total:     money.Naira(order.TotalKobo, true),
		Subtotal:  money.Naira(order.SubtotalKobo, true),
		Discount:  money.Naira(order.DiscountKobo, true),
		Shipping:  money.Naira(order.ShippingKobo, true),
	})
}
