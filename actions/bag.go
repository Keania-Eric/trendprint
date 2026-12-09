package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/cart"
	"app/models"
)

// ItemChange is an add or an absolute quantity update.
type ItemChange struct {
	ProductID int64
	Size      string
	Quantity  int
	Mode      string
}

// ChangeItem updates the session bag and returns the priced quote.
func ChangeItem(r *web.Request, change ItemChange) (Quote, error) {
	product, err := model.Find[models.Product](r, change.ProductID)
	if err != nil {
		return Quote{}, err
	}
	variant, err := model.Query[models.Variant]().
		WhereEq("product_id", product.ID).
		WhereEq("size", change.Size).
		First(r)
	if err != nil {
		return Quote{}, fmt.Errorf("that size is not available")
	}

	bag := cart.Get(r)
	index := -1
	for i, line := range bag.Lines {
		if line.ProductID == change.ProductID && line.Size == change.Size {
			index = i
			break
		}
	}
	qty := change.Quantity
	if change.Mode != "set" {
		if qty < 1 {
			qty = 1
		}
		if index >= 0 {
			qty += bag.Lines[index].Quantity
		}
	}
	if qty > 10 {
		qty = 10
	}
	if qty > 0 && int64(qty) > variant.Stock {
		return Quote{}, fmt.Errorf("only %d left in size %s", variant.Stock, change.Size)
	}
	if qty <= 0 {
		if index >= 0 {
			bag.Lines = append(bag.Lines[:index], bag.Lines[index+1:]...)
		}
	} else if index >= 0 {
		bag.Lines[index].Quantity = qty
	} else {
		bag.Lines = append(bag.Lines, cart.Line{ProductID: change.ProductID, Size: change.Size, Quantity: qty})
	}
	cart.Save(r, bag)
	return Price(r, bag)
}

// ApplyCode stores a discount code, or clears it when code is empty.
func ApplyCode(r *web.Request, code string) (Quote, error) {
	bag := cart.Get(r)
	if code == "" {
		bag.Code = ""
		cart.Save(r, bag)
		return Price(r, bag)
	}
	settings, err := Settings(r)
	if err != nil {
		return Quote{}, err
	}
	if !settings.MatchesCode(code) {
		return Quote{}, fmt.Errorf("that code isn't valid")
	}
	bag.Code = code
	cart.Save(r, bag)
	return Price(r, bag)
}

// KeepBag puts a guest bag back if signing in replaced the session.
func KeepBag(r *web.Request, before cart.Cart) {
	after := cart.Get(r)
	if len(after.Lines) == 0 && (len(before.Lines) > 0 || before.Code != "") {
		cart.Save(r, before)
	}
}

// ClaimOrders attaches guest orders that used this email to the account.
func ClaimOrders(ctx context.Context, user *models.User) error {
	if user == nil {
		return nil
	}
	_, err := db.Exec(ctx,
		"update orders set user_id = ? where user_id is null and lower(email) = ?",
		user.ID, strings.ToLower(user.Email),
	)
	return err
}

// QuoteFor returns the priced bag on the request.
func QuoteFor(ctx context.Context, r *web.Request) (Quote, error) {
	return Price(ctx, cart.Get(r))
}
