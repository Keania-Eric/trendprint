package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/cart"
	"app/models"
	"app/money"
)

// Line is one priced row in the bag.
type Line struct {
	ProductID int64  `json:"product_id"`
	Name      string `json:"name"`
	Size      string `json:"size"`
	Quantity  int    `json:"quantity"`
	Unit      string `json:"unit"`
	Line      string `json:"line"`
	UnitKobo  int64  `json:"unit_kobo"`
	LineKobo  int64  `json:"line_kobo"`
	Image     string `json:"image"`
	Slug      string `json:"slug"`
}

// Quote is the bag priced against current products and settings.
type Quote struct {
	Lines         []Line `json:"lines"`
	SubtotalKobo  int64  `json:"subtotal_kobo"`
	DiscountKobo  int64  `json:"discount_kobo"`
	ShippingKobo  int64  `json:"shipping_kobo"`
	EstimatedKobo int64  `json:"estimated_kobo"`
	TotalKobo     int64  `json:"total_kobo"`
	Subtotal      string `json:"subtotal"`
	Discount      string `json:"discount"`
	Shipping      string `json:"shipping"`
	Estimated     string `json:"estimated"`
	Total         string `json:"total"`
	Code          string `json:"code"`
	CodeValid     bool   `json:"code_valid"`
	Count         int    `json:"count"`
	FreeDelivery  bool   `json:"free_delivery"`
	FreeOver      string `json:"free_over"`
	FreeOverKobo  int64  `json:"free_over_kobo"`
}

// Price builds a quote for the session bag.
func Price(ctx context.Context, bag cart.Cart) (Quote, error) {
	settings, err := Settings(ctx)
	if err != nil {
		return Quote{}, err
	}
	quote := Quote{
		Lines:        []Line{},
		Code:         bag.Code,
		FreeOver:     money.Naira(settings.FreeDeliveryOverKobo, false),
		FreeOverKobo: settings.FreeDeliveryOverKobo,
	}
	if len(bag.Lines) == 0 {
		quote.Subtotal = money.Naira(0, true)
		quote.Discount = money.Naira(0, true)
		quote.Shipping = money.Naira(0, true)
		quote.Estimated = money.Naira(0, true)
		quote.Total = money.Naira(0, true)
		return quote, nil
	}

	ids := make([]int64, 0, len(bag.Lines))
	seen := map[int64]bool{}
	for _, line := range bag.Lines {
		if !seen[line.ProductID] {
			ids = append(ids, line.ProductID)
			seen[line.ProductID] = true
		}
	}
	products, err := model.Query[models.Product]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return Quote{}, err
	}
	byID := map[int64]models.Product{}
	for _, product := range products {
		byID[product.ID] = product
	}
	variants, err := model.Query[models.Variant]().WhereIn("product_id", ids).Get(ctx)
	if err != nil {
		return Quote{}, err
	}
	stock := map[string]int64{}
	for _, variant := range variants {
		stock[key(variant.ProductID, variant.Size)] = variant.Stock
	}

	var subtotal int64
	var count int
	for _, line := range bag.Lines {
		product, ok := byID[line.ProductID]
		if !ok || line.Quantity < 1 {
			continue
		}
		available := stock[key(line.ProductID, line.Size)]
		qty := line.Quantity
		if int64(qty) > available {
			qty = int(available)
		}
		if qty < 1 {
			continue
		}
		lineKobo := product.PriceKobo * int64(qty)
		subtotal += lineKobo
		count += qty
		quote.Lines = append(quote.Lines, Line{
			ProductID: product.ID,
			Name:      product.Name,
			Size:      line.Size,
			Quantity:  qty,
			Unit:      money.Naira(product.PriceKobo, true),
			Line:      money.Naira(lineKobo, true),
			UnitKobo:  product.PriceKobo,
			LineKobo:  lineKobo,
			Image:     product.FrontImage,
			Slug:      product.Slug,
		})
	}

	var discount int64
	if settings.MatchesCode(bag.Code) {
		discount = subtotal * settings.DiscountPercent / 100
		quote.CodeValid = true
	}
	merchandise := subtotal - discount
	shipping := settings.ShippingKobo
	if merchandise <= 0 {
		shipping = 0
	} else if settings.FreeDeliveryOverKobo > 0 && merchandise >= settings.FreeDeliveryOverKobo {
		shipping = 0
		quote.FreeDelivery = true
	}
	total := merchandise + shipping
	quote.SubtotalKobo = subtotal
	quote.DiscountKobo = discount
	quote.ShippingKobo = shipping
	quote.EstimatedKobo = merchandise
	quote.TotalKobo = total
	quote.Count = count
	quote.Subtotal = money.Naira(subtotal, true)
	quote.Discount = money.Naira(discount, true)
	quote.Shipping = money.Naira(shipping, true)
	quote.Estimated = money.Naira(merchandise, true)
	quote.Total = money.Naira(total, true)
	return quote, nil
}

func key(id int64, size string) string {
	return fmt.Sprintf("%d:%s", id, size)
}
