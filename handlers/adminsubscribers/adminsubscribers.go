package adminsubcribers

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type page struct {
	BodyClass   string
	Subscribers []models.Subscriber
}

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.Subscriber]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.subscribers.index", page{BodyClass: "admin", Subscribers: rows})
}

func Destroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Subscriber](r, "subscriber")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/subscribers").With("status", "Subscriber removed.")
}
