package subscribers

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type signup struct {
	Email string `json:"email"`
}

func (f *signup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[signup]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.ToLower(strings.TrimSpace(form.Email))
	err = model.Create(r, &models.Subscriber{Email: email})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Back().With("status", "You're already on the list.")
		}
		return web.Fail(err)
	}
	return web.Back().With("status", "We'll write when the rail changes.")
}
