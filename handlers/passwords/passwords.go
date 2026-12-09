package passwords

import (
	"context"
	"fmt"
	"os"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type forgotForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *forgotForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type resetForm struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *resetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type forgotPage struct{ BodyClass string }

type resetPage struct {
	BodyClass string
	Token     string
	Email     string
	Invalid   bool
}

func ShowForgot(r *web.Request) *web.Response {
	return web.View("auth.forgot", forgotPage{BodyClass: "page"})
}

func Send(r *web.Request) *web.Response {
	form, err := r.Validate[forgotForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		if config.From(ctx).App.Env != "production" {
			fmt.Fprintf(os.Stderr, "password reset link: %s\n", link)
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "If that email has an account, we've sent it a reset link.")
}

func ShowReset(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := r.URL.Query().Get("email")
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("auth.reset", resetPage{
		BodyClass: "page",
		Token:     token,
		Email:     email,
		Invalid:   user == nil,
	})
}

func Reset(r *web.Request) *web.Response {
	form, err := r.Validate[resetForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("login").With("status", "Your password has been reset.")
}
