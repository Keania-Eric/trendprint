package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/adminauth"
	"app/handlers/account"
	"app/handlers/adminlooks"
	"app/handlers/adminorders"
	"app/handlers/adminproducts"
	"app/handlers/adminsessions"
	"app/handlers/adminsettings"
	"app/handlers/adminsubscribers"
	"app/handlers/cartdiscounts"
	"app/handlers/cartitems"
	"app/handlers/cartpage"
	"app/handlers/checkout"
	"app/handlers/home"
	"app/handlers/logins"
	"app/handlers/orders"
	"app/handlers/passwords"
	"app/handlers/paystackhooks"
	"app/handlers/products"
	"app/handlers/registrations"
	"app/handlers/seo"
	"app/handlers/subscribers"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Index).Name("home")
	route.Get("/shop", home.Index).Name("shop")
	route.Get("/products/{product}", products.Show).Name("products.show")

	route.Get("/cart", cartpage.Index).Name("cart.index")
	route.Post("/cart/items", cartitems.Store).Name("cart.items.store")
	route.Post("/cart/discount", cartdiscounts.Store).Name("cart.discounts.store")

	route.Get("/checkout", checkout.Show).Name("checkout.show")
	route.Post("/checkout", checkout.Store).Name("checkout.store")
	route.Get("/checkout/callback", checkout.Callback).Name("checkout.callback")
	route.Get("/orders/{order}", orders.Show).Name("orders.show")
	route.Post("/newsletter", subscribers.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("newsletter")).
		Name("newsletter.store")

	guest := route.Middleware(auth.RedirectIfAuthenticated{})
	guest.Get("/login", logins.Show).Name("login")
	guest.Post("/login", logins.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("login"))
	guest.Get("/register", registrations.Show).Name("register")
	guest.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("register"))
	guest.Get("/forgot-password", passwords.ShowForgot).Name("password.request")
	guest.Post("/forgot-password", passwords.Send).Middleware(middleware.ThrottlePerMinute(5).WithBucket("forgot"))
	guest.Get("/reset-password/{token}", passwords.ShowReset).Name("password.reset")
	guest.Post("/reset-password", passwords.Reset).Middleware(middleware.ThrottlePerMinute(10).WithBucket("reset"))

	route.Post("/logout", logins.Destroy).Name("logout")
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/account", account.Show).Name("account")
		route.Put("/account", account.Update).Name("account.update")
	})

	route.Post("/paystack/webhook", paystackhooks.Store).
		Without(middleware.ValidateCSRFToken{}).
		Name("paystack.webhook")

	route.Get("/robots.txt", seo.Robots).Name("robots")
	route.Get("/sitemap.xml", seo.Sitemap).Name("sitemap")

	route.Get("/admin/login", adminsessions.Show).Name("admin.login")
	route.Post("/admin/login", adminsessions.Store).Name("admin.login.store")
	route.Post("/admin/logout", adminsessions.Destroy).Name("admin.logout")

	route.Prefix("/admin").Middleware(adminauth.Guard{}).WithHead(head.Head{Robots: "noindex, nofollow"}).Group(func(route *routing.Router) {
		route.Get("", adminproducts.Index)
		route.Get("/products", adminproducts.Index).Name("admin.products.index")
		route.Get("/products/create", adminproducts.Create).Name("admin.products.create")
		route.Post("/products", adminproducts.Store).Name("admin.products.store")
		route.Get("/products/{product}/edit", adminproducts.Edit).Name("admin.products.edit")
		route.Put("/products/{product}", adminproducts.Update).Name("admin.products.update")
		route.Delete("/products/{product}", adminproducts.Destroy).Name("admin.products.destroy")

		route.Get("/orders", adminorders.Index).Name("admin.orders.index")
		route.Patch("/orders/{order}", adminorders.Update).Name("admin.orders.update")

		route.Get("/looks", adminlooks.Index).Name("admin.looks.index")
		route.Get("/looks/create", adminlooks.Create).Name("admin.looks.create")
		route.Post("/looks", adminlooks.Store).Name("admin.looks.store")
		route.Get("/looks/{look}/edit", adminlooks.Edit).Name("admin.looks.edit")
		route.Put("/looks/{look}", adminlooks.Update).Name("admin.looks.update")
		route.Delete("/looks/{look}", adminlooks.Destroy).Name("admin.looks.destroy")

		route.Get("/subscribers", adminsubcribers.Index).Name("admin.subscribers.index")
		route.Delete("/subscribers/{subscriber}", adminsubcribers.Destroy).Name("admin.subscribers.destroy")

		route.Get("/settings", adminsettings.Edit).Name("admin.settings.edit")
		route.Put("/settings", adminsettings.Update).Name("admin.settings.update")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
