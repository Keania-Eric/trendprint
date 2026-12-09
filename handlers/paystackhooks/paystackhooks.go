package paystackhooks

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/paystack"
	"app/services"
)

type payload struct {
	Event string `json:"event"`
	Data  struct {
		Reference string `json:"reference"`
		Status    string `json:"status"`
		Amount    int64  `json:"amount"`
		Currency  string `json:"currency"`
	} `json:"data"`
}

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	svc := services.From(r)
	if !paystack.ValidSignature(svc.PaystackSecret, r.Header.Get("X-Paystack-Signature"), body) {
		return web.Abort(http.StatusUnauthorized)
	}
	var event payload
	if err := json.Unmarshal(body, &event); err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if event.Event != "charge.success" || !strings.EqualFold(event.Data.Status, "success") {
		return web.Text("ignored")
	}
	if event.Data.Currency != "" && !strings.EqualFold(event.Data.Currency, "NGN") {
		return web.Abort(http.StatusBadRequest)
	}
	if err := actions.MarkPaid(r, event.Data.Reference, event.Data.Status, event.Data.Amount); err != nil {
		return web.Fail(err)
	}
	return web.Text("ok")
}
