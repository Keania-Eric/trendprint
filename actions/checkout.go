package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/cart"
	"app/models"
	"app/paystack"
	"app/services"
)

// CheckoutInput is the delivery form.
type CheckoutInput struct {
	Name    string
	Phone   string
	Email   string
	Address string
	State   string
	City    string
}

// PlaceOrder freezes the bag into a pending order and returns the Paystack URL.
func PlaceOrder(ctx context.Context, bag cart.Cart, in CheckoutInput) (string, models.Order, error) {
	svc := services.From(ctx)
	if svc == nil || !svc.PaystackReady() {
		return "", models.Order{}, fmt.Errorf("add PAYSTACK_SECRET_KEY before taking payment")
	}
	quote, err := Price(ctx, bag)
	if err != nil {
		return "", models.Order{}, err
	}
	if len(quote.Lines) == 0 {
		return "", models.Order{}, fmt.Errorf("your bag is empty")
	}

	reference, err := newReference()
	if err != nil {
		return "", models.Order{}, err
	}
	order := models.Order{
		Reference:    reference,
		Status:       models.OrderPending,
		UserID:       buyerID(ctx),
		Name:         strings.TrimSpace(in.Name),
		Phone:        strings.TrimSpace(in.Phone),
		Email:        strings.TrimSpace(in.Email),
		Address:      strings.TrimSpace(in.Address),
		State:        in.State,
		City:         strings.TrimSpace(in.City),
		SubtotalKobo: quote.SubtotalKobo,
		DiscountKobo: quote.DiscountKobo,
		ShippingKobo: quote.ShippingKobo,
		TotalKobo:    quote.TotalKobo,
		DiscountCode: "",
	}
	if quote.CodeValid {
		order.DiscountCode = quote.Code
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		items := make([]models.OrderItem, 0, len(quote.Lines))
		for _, line := range quote.Lines {
			items = append(items, models.OrderItem{
				OrderID:       order.ID,
				ProductID:     line.ProductID,
				Name:          line.Name,
				Size:          line.Size,
				Quantity:      int64(line.Quantity),
				UnitPriceKobo: line.UnitKobo,
			})
		}
		return model.CreateMany(ctx, items)
	})
	if err != nil {
		return "", models.Order{}, err
	}

	url, err := paystack.Initialize(ctx, svc.Paystack, paystack.InitializeRequest{
		Email:       order.Email,
		Amount:      order.TotalKobo,
		Reference:   order.Reference,
		CallbackURL: svc.AppURL + "/checkout/callback",
		Metadata: map[string]any{
			"order_id": order.ID,
			"name":     order.Name,
		},
	})
	if err != nil {
		_ = model.Update(ctx, &order, db.Values{"status": models.OrderFailed, "paystack_status": "init_failed"})
		return "", order, err
	}
	return url, order, nil
}

// ConfirmPayment verifies a reference with Paystack and marks the order paid.
func ConfirmPayment(ctx context.Context, reference string) (models.Order, error) {
	svc := services.From(ctx)
	order, err := model.Query[models.Order]().WhereEq("reference", reference).First(ctx)
	if err != nil {
		return models.Order{}, err
	}
	if order.Status == models.OrderPaid || order.Status == models.OrderFulfilled {
		return order, nil
	}
	charge, err := paystack.Verify(ctx, svc.Paystack, reference)
	if err != nil {
		return order, err
	}
	if !strings.EqualFold(charge.Status, "success") {
		return order, fmt.Errorf("payment is %s", charge.Status)
	}
	if charge.Currency != "" && !strings.EqualFold(charge.Currency, "NGN") {
		return order, fmt.Errorf("unexpected currency %s", charge.Currency)
	}
	if err := MarkPaid(ctx, order.Reference, charge.Status, charge.Amount); err != nil {
		return order, err
	}
	return model.Query[models.Order]().WhereEq("reference", reference).First(ctx)
}

// MarkPaid records a successful charge and reduces stock. It is safe to call twice.
func MarkPaid(ctx context.Context, reference, paystackStatus string, amount int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Query[models.Order]().WhereEq("reference", reference).First(ctx)
		if err != nil {
			return err
		}
		if order.Status == models.OrderPaid || order.Status == models.OrderFulfilled {
			return nil
		}
		if amount != 0 && amount != order.TotalKobo {
			return fmt.Errorf("paid amount does not match the order")
		}
		items, err := model.Query[models.OrderItem]().WhereEq("order_id", order.ID).Get(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			if _, err := db.Exec(ctx,
				`update variants set stock = stock - ? where product_id = ? and size = ? and stock >= ?`,
				item.Quantity, item.ProductID, item.Size, item.Quantity,
			); err != nil {
				return err
			}
		}
		return model.Update(ctx, &order, db.Values{
			"status":          models.OrderPaid,
			"paystack_status": paystackStatus,
		})
	})
}

func buyerID(ctx context.Context) *int64 {
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil
	}
	id := user.ID
	return &id
}

func newReference() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "ord_" + hex.EncodeToString(buf), nil
}
