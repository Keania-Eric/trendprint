package cartitems

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type itemInput struct {
	ProductID int64  `json:"product_id"`
	Size      string `json:"size"`
	Quantity  int    `json:"quantity"`
	Mode      string `json:"mode"`
}

func (f *itemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Size, rule.Required, rule.In("S", "M", "L", "XL")),
		rule.Field(&f.Quantity, rule.Min(0), rule.Max(10)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[itemInput]()
	if err != nil {
		return web.Fail(err)
	}
	quote, err := actions.ChangeItem(r, actions.ItemChange{
		ProductID: form.ProductID,
		Size:      form.Size,
		Quantity:  form.Quantity,
		Mode:      form.Mode,
	})
	if err != nil {
		if r.ExpectsJSON() {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Back().With("error", err.Error())
	}
	if r.ExpectsJSON() {
		return web.JSON(quote)
	}
	return web.Back().With("status", "Added to bag.")
}
