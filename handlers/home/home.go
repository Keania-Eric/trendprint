package home

import (
	"html/template"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

// Page is the storefront home page.
type Page struct {
	BodyClass    string
	Category     string
	Search       string
	Garments     []actions.Garment
	Looks        []actions.LookView
	Catalog      template.JS
	LetterKicker string
	LetterWord   string
	LetterSub    string
	LetterImage  string
	FreeOver     string
}

func Index(r *web.Request) *web.Response {
	category := r.URL.Query().Get("category")
	search := r.URL.Query().Get("q")
	catalog, err := actions.LoadCatalog(r, category, search, false)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	name := services.From(r).StoreName
	raw, err := marshal(catalog.Garments)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{
		Title:       "Hoodies and polos",
		Description: "Hoodies and polos, hung on a rail. Premium streetwear, delivered in Nigeria.",
		Images:      []head.Image{{URL: "/looks/fabric.jpg", Alt: name + " cloth"}},
	})
	switch category {
	case "hoodies", "hoodie":
		category = "hoodie"
	case "polos", "polo":
		category = "polo"
	default:
		category = ""
	}
	return web.View("home.index", Page{
		BodyClass:    "home",
		Category:     category,
		Search:       search,
		Garments:     catalog.Garments,
		Looks:        catalog.Looks,
		Catalog:      template.JS(raw),
		LetterKicker: settings.LetterKicker,
		LetterWord:   settings.Word(name),
		LetterSub:    settings.LetterSub,
		LetterImage:  settings.LetterImage,
		FreeOver:     actions.ShopFrame(r, 0).FreeOver,
	})
}
