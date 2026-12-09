// Package cart stores the shopping bag in the session.
package cart

import "go.laravel.com/web"

const key = "cart"

// Line is one size of one product in the bag.
type Line struct {
	ProductID int64  `json:"product_id"`
	Size      string `json:"size"`
	Quantity  int    `json:"quantity"`
}

// Cart is the session bag plus an optional discount code.
type Cart struct {
	Lines []Line `json:"lines"`
	Code  string `json:"code"`
}

// Get reads the bag. A missing bag is empty.
func Get(r *web.Request) Cart {
	c, ok := r.Session().Value[Cart]("cart")
	if !ok {
		return Cart{}
	}
	return c
}

// Save writes the bag back to the session.
func Save(r *web.Request, c Cart) {
	if c.Lines == nil {
		c.Lines = []Line{}
	}
	r.Session().Put(key, c)
}

// Count is the number of pieces in the bag.
func Count(r *web.Request) int {
	n := 0
	for _, line := range Get(r).Lines {
		n += line.Quantity
	}
	return n
}

// Clear removes every line and the code.
func Clear(r *web.Request) {
	r.Session().Forget(key)
}
