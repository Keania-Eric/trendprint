package adminauth

import "go.laravel.com/web"

// Guard sends visitors who have not entered the admin password to the login page.
type Guard struct{}

func (Guard) Handle(r *web.Request, next web.Next) *web.Response {
	ok, _ := r.Session().Value[bool]("admin")
	if !ok {
		return web.Redirect("/admin/login")
	}
	return next(r)
}
