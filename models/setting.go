package models

import (
	"strings"
	"time"
)

// Setting is the single shop configuration row.
type Setting struct {
	ID                   int64     `json:"id"`
	ShippingKobo         int64     `json:"shipping_kobo"`
	FreeDeliveryOverKobo int64     `json:"free_delivery_over_kobo"`
	DiscountCode         string    `json:"discount_code"`
	DiscountPercent      int64     `json:"discount_percent"`
	LetterKicker         string    `json:"letter_kicker"`
	LetterWord           string    `json:"letter_word"`
	LetterSub            string    `json:"letter_sub"`
	LetterImage          string    `json:"letter_image"`
	StudioAddress        string    `json:"studio_address"`
	StudioHours          string    `json:"studio_hours"`
	SocialInstagram      string    `json:"social_instagram"`
	SocialEmail          string    `json:"social_email"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// MatchesCode reports whether code is the configured discount.
func (s Setting) MatchesCode(code string) bool {
	code = strings.TrimSpace(code)
	if code == "" || s.DiscountCode == "" || s.DiscountPercent <= 0 {
		return false
	}
	return strings.EqualFold(code, strings.TrimSpace(s.DiscountCode))
}

// Word is the giant letters-section word, falling back to the store name.
func (s Setting) Word(store string) string {
	if strings.TrimSpace(s.LetterWord) == "" {
		return store
	}
	return s.LetterWord
}
