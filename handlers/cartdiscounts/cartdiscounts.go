package cartdiscounts

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type codeInput struct {
	Code string `json:"code"`
}

func (f *codeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Max(40)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[codeInput]()
	if err != nil {
		return web.Fail(err)
	}
	quote, err := actions.ApplyCode(r, form.Code)
	if err != nil {
		if r.ExpectsJSON() {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Back().With("error", err.Error())
	}
	if r.ExpectsJSON() {
		return web.JSON(quote)
	}
	return web.Back().With("status", "Code applied.")
}
