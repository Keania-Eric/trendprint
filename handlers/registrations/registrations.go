package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/cart"
	"app/models"
)

type signUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (f *signUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190), model.Unique[models.User]()),
		rule.Field(&f.Phone, rule.Required, rule.Min(7), rule.Max(20)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type page struct {
	BodyClass string
}

func Show(r *web.Request) *web.Response {
	return web.View("auth.register", page{BodyClass: "page"})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[signUp]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	before := cart.Get(r)
	user := models.User{Name: form.Name, Email: form.Email, Phone: form.Phone, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	actions.KeepBag(r, before)
	if err := actions.ClaimOrders(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("account")
}
