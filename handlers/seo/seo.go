package seo

import (
	"net/http"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Robots(r *web.Request) *web.Response {
	base := services.From(r).AppURL
	body := "User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /checkout\nSitemap: " + base + "/sitemap.xml\n"
	return web.Text(body).WithHeader("Content-Type", "text/plain; charset=utf-8")
}

func Sitemap(r *web.Request) *web.Response {
	base := services.From(r).AppURL
	products, err := model.Query[models.Product]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, path := range []string{"/", "/shop"} {
		b.WriteString("<url><loc>" + base + path + "</loc></url>")
	}
	for _, product := range products {
		b.WriteString("<url><loc>" + base + "/products/" + product.Slug + "</loc></url>")
	}
	b.WriteString("</urlset>")
	return web.Text(b.String()).WithHeader("Content-Type", "application/xml; charset=utf-8").WithStatus(http.StatusOK)
}
