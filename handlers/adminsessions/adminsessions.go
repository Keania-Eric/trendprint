package adminsessions

import (
	"crypto/subtle"

	"go.laravel.com/web"

	"app/services"
)

type Page struct {
	BodyClass string
}

func Show(r *web.Request) *web.Response {
	if ok, _ := r.Session().Value[bool]("admin"); ok {
		return web.Redirect("/admin/products")
	}
	return web.View("admin.login", Page{BodyClass: "admin"})
}

func Store(r *web.Request) *web.Response {
	password := r.FormValue("password")
	want := services.From(r).AdminPassword
	if want == "" || password == "" || subtle.ConstantTimeCompare([]byte(password), []byte(want)) != 1 {
		return web.Redirect("/admin/login").With("error", "That password doesn't match.")
	}
	r.Session().Regenerate()
	r.Session().Put("admin", true)
	return web.Redirect("/admin/products")
}

func Destroy(r *web.Request) *web.Response {
	r.Session().Invalidate()
	return web.Redirect("/admin/login")
}
