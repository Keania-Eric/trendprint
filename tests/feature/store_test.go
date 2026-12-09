package feature_test

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCartTotalsIncludeDiscountAndLeaveShippingOutOfTheEstimate(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product)
	if err := model.Create(client.Context(), &models.Variant{ProductID: product.ID, Size: "M", Stock: 8}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Setting{
		ShippingKobo:         50_000,
		FreeDeliveryOverKobo: 10_000_000,
		DiscountCode:         "SAVE10",
		DiscountPercent:      10,
	}); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/cart/items", map[string]any{
		"product_id": product.ID,
		"size":       "M",
		"quantity":   2,
		"mode":       "add",
	}).AssertOK()

	client.PostJSON("/cart/discount", map[string]any{"code": "SAVE10"}).AssertOK()

	client.Get("/cart").AssertOK().
		AssertSee(`"subtotal_kobo":1000000`).
		AssertSee(`"discount_kobo":100000`).
		AssertSee(`"estimated_kobo":900000`).
		AssertSee(`"shipping_kobo":50000`).
		AssertSee(`"total_kobo":950000`)
}

func TestCheckoutStartsPaystackAndTheCallbackMarksTheOrderPaid(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"PAYSTACK_SECRET_KEY": "sk_test_example",
		"APP_URL":             "http://127.0.0.1:8000",
	}))
	product := client.Create(factories.Product)
	if err := model.Create(client.Context(), &models.Variant{ProductID: product.ID, Size: "L", Stock: 4}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Setting{ShippingKobo: 0}); err != nil {
		t.Fatal(err)
	}

	pay := httpclienttest.New(client).
		Respond("api.paystack.co/transaction/initialize", httpclienttest.JSON(map[string]any{
			"status":  true,
			"message": "Authorization URL created",
			"data": map[string]any{
				"authorization_url": "https://checkout.paystack.com/testauth",
				"access_code":       "abc",
				"reference":         "from-paystack",
			},
		})).
		Respond("api.paystack.co/transaction/verify/*", httpclienttest.JSON(map[string]any{
			"status":  true,
			"message": "Verification successful",
			"data": map[string]any{
				"status":    "success",
				"amount":    500000,
				"currency":  "NGN",
				"reference": "ord_test",
			},
		}))

	client.PostJSON("/cart/items", map[string]any{
		"product_id": product.ID,
		"size":       "L",
		"quantity":   1,
		"mode":       "add",
	}).AssertOK()

	client.Post("/checkout", url.Values{
		"name":    {"Ada Okonkwo"},
		"phone":   {"08030000000"},
		"email":   {"ada@example.com"},
		"address": {"14 Creek Road"},
		"state":   {"Rivers"},
		"city":    {"Port Harcourt"},
	}).AssertRedirect("https://checkout.paystack.com/testauth")

	pay.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.Data()["email"] == "ada@example.com" && req.Data()["amount"] == float64(500000)
	})

	client.AssertDatabaseHas("orders", db.Values{"email": "ada@example.com", "status": "pending", "total_kobo": int64(500000)})

	order, err := model.Query[models.Order]().WhereEq("email", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/checkout/callback?reference=" + order.Reference).
		AssertRedirect("/orders/" + order.Reference)

	client.AssertDatabaseHas("orders", db.Values{"reference": order.Reference, "status": "paid"})
	updated, err := model.Query[models.Variant]().WhereEq("product_id", product.ID).WhereEq("size", "L").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Stock != 3 {
		t.Fatalf("stock = %d, want 3", updated.Stock)
	}
}

func TestPaystackWebhookRejectsABadSignatureAndAcceptsAGoodOne(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"PAYSTACK_SECRET_KEY": "sk_test_example",
	}))
	order := models.Order{
		Reference:    "ord_webhook",
		Status:       models.OrderPending,
		Name:         "Ada",
		Phone:        "08030000000",
		Email:        "ada@example.com",
		Address:      "14 Creek Road",
		State:        "Rivers",
		City:         "Port Harcourt",
		SubtotalKobo: 500000,
		TotalKobo:    500000,
	}
	if err := model.Create(client.Context(), &order); err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"event":"charge.success","data":{"reference":"ord_webhook","status":"success","amount":500000,"currency":"NGN"}}`)

	client.WithHeader("X-Paystack-Signature", "nope").
		PostBody("/paystack/webhook", "application/json", body).
		AssertUnauthorized()

	client.AssertDatabaseHas("orders", db.Values{"reference": "ord_webhook", "status": "pending"})

	mac := hmac.New(sha512.New, []byte("sk_test_example"))
	mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	client.WithHeader("X-Paystack-Signature", signature).
		PostBody("/paystack/webhook", "application/json", body).
		AssertOK()

	client.AssertDatabaseHas("orders", db.Values{"reference": "ord_webhook", "status": "paid"})
}

func TestAdminRequiresThePassword(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_PASSWORD": "secret",
	}))

	client.Get("/admin/products").AssertRedirect("/admin/login")
	client.Post("/admin/login", url.Values{"password": {"nope"}}).AssertRedirect("/admin/login")
	client.Get("/admin/products").AssertRedirect("/admin/login")
	client.Post("/admin/login", url.Values{"password": {"secret"}}).AssertRedirect("/admin/products")
	client.Get("/admin/products").AssertOK().AssertSee("Products")
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Get("/admin/products").AssertRedirect("/admin/login")
}
