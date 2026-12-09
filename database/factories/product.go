package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Product makes a hoodie priced at ₦5,000.00.
var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:        "Test Hoodie",
		Slug:        fake.Unique().Slug(),
		Category:    models.CategoryHoodie,
		ColorName:   "Oat",
		Description: "A test piece.",
		Fit:         "Relaxed",
		Material:    "Fleece",
		PriceKobo:   500_000,
		FrontImage:  "/garments/mile-hoodie-front.svg",
		BackImage:   "/garments/mile-hoodie-back.svg",
		Featured:    true,
		Sort:        1,
	}
})
