package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "store", Run: store, WithoutEvents: true},
}

func store(ctx context.Context) error {
	if _, err := model.Query[models.Setting]().OrderBy("id").First(ctx); err != nil {
		setting := models.Setting{
			ShippingKobo:         350_000,
			FreeDeliveryOverKobo: 15_000_000,
			DiscountCode:         "MILE10",
			DiscountPercent:      10,
			LetterKicker:         "A season on the water",
			LetterSub:            "New pieces. Same light.",
			LetterImage:          "/looks/fabric.jpg",
			StudioAddress:        "12 Aba Road, Port Harcourt",
			StudioHours:          "Tue–Sun, 11:00–19:00",
			SocialInstagram:      "https://instagram.com",
			SocialEmail:          "studio@example.com",
		}
		if err := model.Create(ctx, &setting); err != nil {
			return err
		}
	}

	existing, err := model.Query[models.Product]().Limit(1).Get(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}

	type seed struct {
		name, slug, category, color, description, fit, material string
		price                                                   int64
		sort                                                    int64
		stocks                                                  [4]int64
	}
	rows := []seed{
		{"Mile Hoodie", "mile-hoodie", "hoodie", "Coral", "Heavy fleece with a coral wash. Cut to fall easy, with nothing loud on the chest.", "Relaxed, dropped shoulder", "Brushed fleece, 460 gsm", 89000, 1, [4]int64{6, 8, 8, 4}},
		{"Market Hoodie", "market-hoodie", "hoodie", "Night", "Inked navy fleece with a single pink bar across the chest.", "Boxy", "Brushed fleece, 480 gsm", 96000, 2, [4]int64{4, 6, 6, 3}},
		{"Court Hoodie", "court-hoodie", "hoodie", "Flamingo", "Cream fleece, flamingo pink along the hood lining.", "Cropped", "Brushed fleece, 440 gsm", 84000, 3, [4]int64{5, 7, 5, 2}},
		{"Last Light Hoodie", "last-light-hoodie", "hoodie", "Amber", "Amber falling into violet, the hour the city turns its lights on.", "Oversized", "Brushed fleece, 500 gsm", 110000, 4, [4]int64{3, 5, 5, 3}},
		{"Biscayne Polo", "biscayne-polo", "polo", "Tide", "Cream pique with a tide-teal collar and a clean placket.", "Straight", "Cotton pique, 220 gsm", 45000, 5, [4]int64{8, 10, 8, 4}},
		{"Shadow Polo", "shadow-polo", "polo", "Palm", "Deep palm green. A short sleeve that sits close and quiet.", "Slim", "Cotton pique, 220 gsm", 52000, 6, [4]int64{4, 8, 6, 2}},
		{"Pier Polo", "pier-polo", "polo", "Sunset", "Salmon pique with a warm bar at the chest.", "Relaxed", "Cotton pique, 200 gsm", 48000, 7, [4]int64{6, 8, 6, 3}},
		{"Marina Polo", "marina-polo", "polo", "Navy", "Night navy with a thin gold line at the cuff.", "Tailored", "Cotton pique, 230 gsm", 42000, 8, [4]int64{5, 7, 7, 4}},
	}
	sizes := []string{"S", "M", "L", "XL"}
	for _, row := range rows {
		product := models.Product{
			Name:        row.name,
			Slug:        row.slug,
			Category:    row.category,
			ColorName:   row.color,
			Description: row.description,
			Fit:         row.fit,
			Material:    row.material,
			PriceKobo:   row.price * 100,
			FrontImage:  "/garments/" + row.slug + "-front.svg",
			BackImage:   "/garments/" + row.slug + "-back.svg",
			SideImage:   "/garments/" + row.slug + "-side.svg",
			Featured:    true,
			Sort:        row.sort,
		}
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		for i, size := range sizes {
			if err := model.Create(ctx, &models.Variant{
				ProductID: product.ID,
				Size:      size,
				Stock:     row.stocks[i],
			}); err != nil {
				return err
			}
		}
	}

	looks := []struct {
		title, image, slug string
		sort               int64
	}{
		{"Coral hour", "/looks/coral.jpg", "mile-hoodie", 1},
		{"Palm shade", "/looks/palm.jpg", "shadow-polo", 2},
		{"Night market", "/looks/night.jpg", "market-hoodie", 3},
	}
	for _, look := range looks {
		product, err := model.Query[models.Product]().WhereEq("slug", look.slug).First(ctx)
		if err != nil {
			return err
		}
		id := product.ID
		if err := model.Create(ctx, &models.Look{
			Title:     look.title,
			ProductID: &id,
			Image:     look.image,
			Sort:      look.sort,
		}); err != nil {
			return err
		}
	}
	return nil
}
