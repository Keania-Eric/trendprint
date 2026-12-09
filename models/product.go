package models

import "time"

const (
	CategoryHoodie = "hoodie"
	CategoryPolo   = "polo"

	SizeS  = "S"
	SizeM  = "M"
	SizeL  = "L"
	SizeXL = "XL"
)

// Sizes is the order size buttons use.
var Sizes = []string{SizeS, SizeM, SizeL, SizeXL}

// Product is one hoodie or polo.
type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Category    string    `json:"category"`
	ColorName   string    `json:"color_name"`
	Description string    `json:"description"`
	Fit         string    `json:"fit"`
	Material    string    `json:"material"`
	PriceKobo   int64     `json:"price_kobo"`
	FrontImage  string    `json:"front_image"`
	BackImage   string    `json:"back_image"`
	SideImage   string    `json:"side_image"`
	Featured    bool      `json:"featured"`
	Sort        int64     `json:"sort"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CategoryLabel is the word shown beside a colour, such as "Hoodie".
func (p Product) CategoryLabel() string {
	if p.Category == CategoryPolo {
		return "Polo"
	}
	return "Hoodie"
}
