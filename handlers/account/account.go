package account

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/money"
	"app/nigeria"
)

type addressForm struct {
	Phone   string `json:"phone"`
	Address string `json:"address"`
	State   string `json:"state"`
	City    string `json:"city"`
}

func (f *addressForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rule.Min(7), rule.Max(20)),
		rule.Field(&f.Address, rule.Max(240)),
		rule.Field(&f.State, rule.In(append([]string{""}, nigeria.States...)...)),
		rule.Field(&f.City, rule.Max(80)),
	)
}

type row struct {
	Order models.Order
	Total string
}

type page struct {
	BodyClass string
	User      *models.User
	Orders    []row
	States    []string
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	orders, err := model.Query[models.Order]().WhereEq("user_id", user.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]row, 0, len(orders))
	for _, order := range orders {
		rows = append(rows, row{Order: order, Total: money.Naira(order.TotalKobo, true)})
	}
	return web.View("account.show", page{
		BodyClass: "page",
		User:      user,
		Orders:    rows,
		States:    nigeria.States,
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[addressForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{
		"phone":   form.Phone,
		"address": form.Address,
		"state":   form.State,
		"city":    form.City,
	}); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("account").With("status", "Address saved.")
}
