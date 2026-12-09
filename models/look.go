package models

import "time"

// Look is one frame in the desktop lookbook.
type Look struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	ProductID *int64    `json:"product_id"`
	Image     string    `json:"image"`
	Cutout    string    `json:"cutout"`
	Sort      int64     `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
