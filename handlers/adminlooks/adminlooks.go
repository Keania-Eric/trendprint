package adminlooks

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type lookForm struct {
	Title     string      `json:"title"`
	ProductID int64       `json:"product_id"`
	Sort      int64       `json:"sort"`
	Image     *web.Upload `json:"image"`
	Cutout    *web.Upload `json:"cutout"`
}

func (f *lookForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(80)),
		rule.Field(&f.ProductID, rule.Min(0)),
		rule.Field(&f.Sort, rule.Min(0), rule.Max(1000)),
		rule.Field(&f.Image, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(8192)),
		rule.Field(&f.Cutout, rule.Mimes("png", "jpg", "jpeg", "webp", "svg"), rule.Max(4096)),
	)
}

type listPage struct {
	BodyClass string
	Looks     []models.Look
}

type formPage struct {
	BodyClass string
	Look      models.Look
	Products  []models.Product
	Editing   bool
}

func Index(r *web.Request) *web.Response {
	looks, err := model.Query[models.Look]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.looks.index", listPage{BodyClass: "admin", Looks: looks})
}

func Create(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.looks.form", formPage{BodyClass: "admin", Products: products})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[lookForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Image == nil {
		return web.Invalid("image", "A lookbook photo is required.")
	}
	image, err := actions.StoreImage(r, form.Image)
	if err != nil {
		return web.Fail(err)
	}
	cutout := ""
	if form.Cutout != nil {
		cutout, err = actions.StoreImage(r, form.Cutout)
		if err != nil {
			return web.Fail(err)
		}
	}
	look := models.Look{Title: form.Title, Image: image, Cutout: cutout, Sort: form.Sort}
	if form.ProductID > 0 {
		id := form.ProductID
		look.ProductID = &id
	}
	if err := model.Create(r, &look); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/looks").With("status", "Look saved.")
}

func Edit(r *web.Request) *web.Response {
	look, err := model.FromRoute[models.Look](r, "look")
	if err != nil {
		return web.Fail(err)
	}
	products, err := model.Query[models.Product]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.looks.form", formPage{BodyClass: "admin", Look: look, Products: products, Editing: true})
}

func Update(r *web.Request) *web.Response {
	look, err := model.FromRoute[models.Look](r, "look")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[lookForm]()
	if err != nil {
		return web.Fail(err)
	}
	image := look.Image
	cutout := look.Cutout
	if form.Image != nil {
		next, err := actions.StoreImage(r, form.Image)
		if err != nil {
			return web.Fail(err)
		}
		actions.DeleteStored(r, image)
		image = next
	}
	if form.Cutout != nil {
		next, err := actions.StoreImage(r, form.Cutout)
		if err != nil {
			return web.Fail(err)
		}
		actions.DeleteStored(r, cutout)
		cutout = next
	}
	values := db.Values{
		"title":      form.Title,
		"image":      image,
		"cutout":     cutout,
		"sort":       form.Sort,
		"product_id": nil,
	}
	if form.ProductID > 0 {
		values["product_id"] = form.ProductID
	}
	if err := model.Update(r, &look, values); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/looks").With("status", "Look updated.")
}

func Destroy(r *web.Request) *web.Response {
	look, err := model.FromRoute[models.Look](r, "look")
	if err != nil {
		return web.Fail(err)
	}
	actions.DeleteStored(r, look.Image)
	actions.DeleteStored(r, look.Cutout)
	if err := model.Delete(r, &look); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/looks").With("status", "Look deleted.")
}
