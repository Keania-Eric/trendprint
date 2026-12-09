package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/money"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(actions.Share))
		},
		Views: resources.Views,
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{
				"naira":      func(kobo int64) string { return money.Naira(kobo, true) },
				"nairaWhole": func(kobo int64) string { return money.Naira(kobo, false) },
			}
		},
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Listeners:  listeners.All,
		Jobs:       jobs.All,
		Services:   laravel.BuildServices(services.New),
		Head: head.Config{
			Defaults: head.Head{
				Description: "Hoodies and polos on a hanging rail. Premium streetwear, priced in naira and delivered across Nigeria.",
				Canonical:   head.CurrentURL(),
				Type:        "website",
				TwitterCard: "summary_large_image",
				Images:      []head.Image{{URL: "/looks/fabric.jpg", Alt: "Sun-faded cloth"}},
			},
			Errors: func(status int) head.Head {
				return head.Head{Robots: "noindex, follow"}
			},
		},
	}
}
