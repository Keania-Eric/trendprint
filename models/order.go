package models

import "time"

const (
	OrderPending   = "pending"
	OrderPaid      = "paid"
	OrderFulfilled = "fulfilled"
	OrderCancelled = "cancelled"
	OrderFailed    = "failed"
)

// OrderStatuses are the values an admin can set.
var OrderStatuses = []string{OrderPending, OrderPaid, OrderFulfilled, OrderCancelled, OrderFailed}

// Order is a checkout that may or may not have been paid.
type Order struct {
	ID             int64     `json:"id"`
	Reference      string    `json:"reference"`
	Status         string    `json:"status"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	Address        string    `json:"address"`
	State          string    `json:"state"`
	City           string    `json:"city"`
	SubtotalKobo   int64     `json:"subtotal_kobo"`
	DiscountKobo   int64     `json:"discount_kobo"`
	ShippingKobo   int64     `json:"shipping_kobo"`
	TotalKobo      int64     `json:"total_kobo"`
	DiscountCode   string    `json:"discount_code"`
	PaystackStatus string    `json:"paystack_status"`
	UserID         *int64    `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// OrderItem is one line frozen at checkout.
type OrderItem struct {
	ID            int64     `json:"id"`
	OrderID       int64     `json:"order_id"`
	ProductID     int64     `json:"product_id"`
	Name          string    `json:"name"`
	Size          string    `json:"size"`
	Quantity      int64     `json:"quantity"`
	UnitPriceKobo int64     `json:"unit_price_kobo"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
