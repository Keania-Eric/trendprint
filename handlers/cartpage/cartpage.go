package cartpage

import "go.laravel.com/web"

import "app/actions"

func Index(r *web.Request) *web.Response {
	quote, err := actions.QuoteFor(r, r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(quote)
}
