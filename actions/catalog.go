package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/money"
)

// SizeStock is one size button.
type SizeStock struct {
	Label     string `json:"label"`
	Stock     int64  `json:"stock"`
	Available bool   `json:"available"`
}

// Garment is a product shaped for pages and the browser.
type Garment struct {
	ID            int64       `json:"id"`
	Name          string      `json:"name"`
	Color         string      `json:"color"`
	Slug          string      `json:"slug"`
	Category      string      `json:"category"`
	CategoryLabel string      `json:"categoryLabel"`
	Price         string      `json:"price"`
	PriceTag      string      `json:"priceTag"`
	PriceKobo     int64       `json:"priceKobo"`
	Description   string      `json:"description"`
	Fit           string      `json:"fit"`
	Material      string      `json:"material"`
	Front         string      `json:"front"`
	Back          string      `json:"back"`
	Side          string      `json:"side"`
	Sizes         []SizeStock `json:"sizes"`
	Index         int         `json:"index"`
	Total         int         `json:"total"`
	IndexLabel    string      `json:"indexLabel"`
	TotalLabel    string      `json:"totalLabel"`
}

// LookView is one lookbook frame.
type LookView struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Image    string `json:"image"`
	Cutout   string `json:"cutout"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Category string `json:"category"`
	Slug     string `json:"slug"`
}

// Catalog is everything the home page renders.
type Catalog struct {
	Garments []Garment
	Looks    []LookView
}

// LoadCatalog reads products, optionally filtered, plus every look.
func LoadCatalog(ctx context.Context, category, search string, featuredOnly bool) (Catalog, error) {
	q := model.Query[models.Product]().OrderBy("sort").OrderBy("id")
	switch category {
	case "hoodies", models.CategoryHoodie:
		q = q.WhereEq("category", models.CategoryHoodie)
	case "polos", models.CategoryPolo:
		q = q.WhereEq("category", models.CategoryPolo)
	}
	if featuredOnly {
		q = q.WhereEq("featured", true)
	}
	products, err := q.Get(ctx)
	if err != nil {
		return Catalog{}, err
	}
	if search != "" {
		needle := strings.ToLower(strings.TrimSpace(search))
		filtered := make([]models.Product, 0, len(products))
		for _, product := range products {
			hay := strings.ToLower(product.Name + " " + product.ColorName + " " + product.Category)
			if strings.Contains(hay, needle) {
				filtered = append(filtered, product)
			}
		}
		products = filtered
	}

	variants, err := variantsFor(ctx, products)
	if err != nil {
		return Catalog{}, err
	}
	garments := make([]Garment, 0, len(products))
	total := len(products)
	for i, product := range products {
		garments = append(garments, present(product, variants[product.ID], i+1, total))
	}

	looks, err := loadLooks(ctx, products)
	if err != nil {
		return Catalog{}, err
	}
	return Catalog{Garments: garments, Looks: looks}, nil
}

// FindGarment loads one product by slug with its sizes.
func FindGarment(ctx context.Context, slug string) (Garment, error) {
	product, err := model.Query[models.Product]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		return Garment{}, err
	}
	variants, err := model.Query[models.Variant]().WhereEq("product_id", product.ID).Get(ctx)
	if err != nil {
		return Garment{}, err
	}
	by := map[int64][]models.Variant{product.ID: variants}
	return present(product, by[product.ID], 1, 1), nil
}

func variantsFor(ctx context.Context, products []models.Product) (map[int64][]models.Variant, error) {
	out := map[int64][]models.Variant{}
	if len(products) == 0 {
		return out, nil
	}
	ids := make([]int64, len(products))
	for i, product := range products {
		ids[i] = product.ID
	}
	rows, err := model.Query[models.Variant]().WhereIn("product_id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ProductID] = append(out[row.ProductID], row)
	}
	return out, nil
}

func present(product models.Product, rows []models.Variant, index, total int) Garment {
	stock := map[string]int64{}
	for _, row := range rows {
		stock[row.Size] = row.Stock
	}
	sizes := make([]SizeStock, 0, len(models.Sizes))
	for _, size := range models.Sizes {
		n := stock[size]
		sizes = append(sizes, SizeStock{Label: size, Stock: n, Available: n > 0})
	}
	back := product.BackImage
	if back == "" {
		back = product.FrontImage
	}
	return Garment{
		ID:            product.ID,
		Name:          product.Name,
		Color:         product.ColorName,
		Slug:          product.Slug,
		Category:      product.Category,
		CategoryLabel: product.CategoryLabel(),
		Price:         money.Naira(product.PriceKobo, true),
		PriceTag:      money.Naira(product.PriceKobo, false),
		PriceKobo:     product.PriceKobo,
		Description:   product.Description,
		Fit:           product.Fit,
		Material:      product.Material,
		Front:         product.FrontImage,
		Back:          back,
		Side:          product.SideImage,
		Sizes:         sizes,
		Index:         index,
		Total:         total,
		IndexLabel:    pad(index),
		TotalLabel:    pad(total),
	}
}

func pad(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func loadLooks(ctx context.Context, known []models.Product) ([]LookView, error) {
	rows, err := model.Query[models.Look]().OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.Product{}
	for _, product := range known {
		byID[product.ID] = product
	}
	// Looks may point at products filtered out of the rail. Load any we missed.
	var missing []int64
	for _, look := range rows {
		if look.ProductID != nil {
			if _, ok := byID[*look.ProductID]; !ok {
				missing = append(missing, *look.ProductID)
			}
		}
	}
	if len(missing) > 0 {
		extra, err := model.Query[models.Product]().WhereIn("id", missing).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, product := range extra {
			byID[product.ID] = product
		}
	}
	views := make([]LookView, 0, len(rows))
	for _, look := range rows {
		view := LookView{ID: look.ID, Title: look.Title, Image: look.Image, Cutout: look.Cutout, Name: look.Title}
		if look.ProductID != nil {
			if product, ok := byID[*look.ProductID]; ok {
				view.Name = product.Name
				view.Color = product.ColorName
				view.Category = product.CategoryLabel()
				view.Slug = product.Slug
				if view.Cutout == "" {
					view.Cutout = product.FrontImage
				}
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// Settings returns the shop row, or sensible defaults when it has not been seeded.
func Settings(ctx context.Context) (models.Setting, error) {
	row, err := model.Query[models.Setting]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return models.Setting{
			ShippingKobo:         350_000,
			FreeDeliveryOverKobo: 15_000_000,
			LetterKicker:         "A season on the water",
			LetterSub:            "New pieces. Same light.",
			LetterImage:          "/looks/fabric.jpg",
			StudioAddress:        "12 Aba Road, Port Harcourt",
			StudioHours:          "Tue–Sun, 11:00–19:00",
			SocialEmail:          "studio@example.com",
		}, nil
	}
	return row, err
}
