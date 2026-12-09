package adminorders

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/money"
)

type row struct {
	Order models.Order
	Total string
}

type page struct {
	BodyClass string
	Orders    []row
}

type statusForm struct {
	Status string `json:"status"`
}

func (f *statusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.OrderStatuses...)),
	)
}

func Index(r *web.Request) *web.Response {
	orders, err := model.Query[models.Order]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]row, 0, len(orders))
	for _, order := range orders {
		rows = append(rows, row{Order: order, Total: money.Naira(order.TotalKobo, true)})
	}
	return web.View("admin.orders.index", page{BodyClass: "admin", Orders: rows})
}

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[statusForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &order, db.Values{"status": form.Status}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/orders").With("status", "Order updated.")
}
