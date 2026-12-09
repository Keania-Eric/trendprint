package products

import (
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/actions"
)

// Page is a single product.
type Page struct {
	BodyClass string
	Garment   actions.Garment
	FreeOver  string
}

func Show(r *web.Request) *web.Response {
	garment, err := actions.FindGarment(r, r.PathValue("product"))
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{
		Title:       garment.Name + " in " + garment.Color,
		Description: garment.Description,
		Type:        "product",
		Images:      []head.Image{{URL: garment.Front, Alt: garment.Name + " in " + garment.Color}},
	})
	return web.View("products.show", Page{
		BodyClass: "page",
		Garment:   garment,
		FreeOver:  actions.ShopFrame(r, 0).FreeOver,
	})
}
