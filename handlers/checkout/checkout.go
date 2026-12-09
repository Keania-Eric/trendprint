package checkout

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/cart"
	"app/models"
	"app/nigeria"
)

type form struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
	State   string `json:"state"`
	City    string `json:"city"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Phone, rule.Required, rule.Min(7), rule.Max(20)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190)),
		rule.Field(&f.Address, rule.Required, rule.Max(240)),
		rule.Field(&f.State, rule.Required, rule.In(nigeria.States...)),
		rule.Field(&f.City, rule.Required, rule.Max(80)),
	)
}

// Page is the checkout form.
type Page struct {
	BodyClass string
	Quote     actions.Quote
	States    []string
	Name      string
	Phone     string
	Email     string
	Address   string
	State     string
	City      string
}

func Show(r *web.Request) *web.Response {
	quote, err := actions.QuoteFor(r, r)
	if err != nil {
		return web.Fail(err)
	}
	if len(quote.Lines) == 0 {
		return web.Redirect("/").With("error", "Your bag is empty.")
	}
	page := Page{BodyClass: "page", Quote: quote, States: nigeria.States}
	if user := models.CurrentUser(r); user != nil {
		page.Name = user.Name
		page.Phone = user.Phone
		page.Email = user.Email
		page.Address = user.Address
		page.State = user.State
		page.City = user.City
	}
	return web.View("checkout.show", page)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	url, _, err := actions.PlaceOrder(r, cart.Get(r), actions.CheckoutInput{
		Name:    input.Name,
		Phone:   input.Phone,
		Email:   input.Email,
		Address: input.Address,
		State:   input.State,
		City:    input.City,
	})
	if err != nil {
		return web.Back().With("error", err.Error())
	}
	return web.Redirect(url)
}

func Callback(r *web.Request) *web.Response {
	reference := r.URL.Query().Get("reference")
	if reference == "" {
		reference = r.URL.Query().Get("trxref")
	}
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return web.Redirect("/checkout").With("error", "Missing payment reference.")
	}
	order, err := actions.ConfirmPayment(r, reference)
	if err != nil {
		return web.Redirect("/checkout").With("error", err.Error())
	}
	cart.Clear(r)
	return web.Redirect("/orders/"+order.Reference).With("status", "Payment confirmed.")
}
