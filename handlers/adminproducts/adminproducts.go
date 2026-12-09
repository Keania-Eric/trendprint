package adminproducts

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type productForm struct {
	Name        string      `json:"name"`
	Category    string      `json:"category"`
	ColorName   string      `json:"color_name"`
	Description string      `json:"description"`
	Fit         string      `json:"fit"`
	Material    string      `json:"material"`
	Price       int64       `json:"price"`
	StockS      int64       `json:"stock_s"`
	StockM      int64       `json:"stock_m"`
	StockL      int64       `json:"stock_l"`
	StockXL     int64       `json:"stock_xl"`
	Featured    int         `json:"featured"`
	Front       *web.Upload `json:"front"`
	Back        *web.Upload `json:"back"`
}

func (f *productForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Category, rule.Required, rule.In(models.CategoryHoodie, models.CategoryPolo)),
		rule.Field(&f.ColorName, rule.Required, rule.Max(40)),
		rule.Field(&f.Description, rule.Max(4000)),
		rule.Field(&f.Fit, rule.Max(80)),
		rule.Field(&f.Material, rule.Max(120)),
		rule.Field(&f.Price, rule.Required, rule.Min(1), rule.Max(10_000_000)),
		rule.Field(&f.StockS, rule.Min(0), rule.Max(10000)),
		rule.Field(&f.StockM, rule.Min(0), rule.Max(10000)),
		rule.Field(&f.StockL, rule.Min(0), rule.Max(10000)),
		rule.Field(&f.StockXL, rule.Min(0), rule.Max(10000)),
		rule.Field(&f.Featured, rule.Min(0), rule.Max(1)),
		rule.Field(&f.Front, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(4096)),
		rule.Field(&f.Back, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(4096)),
	)
}

type listPage struct {
	BodyClass string
	Products  []models.Product
}

type formPage struct {
	BodyClass  string
	Product    models.Product
	PriceNaira int64
	StockS     int64
	StockM     int64
	StockL     int64
	StockXL    int64
	Editing    bool
}

func Index(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.products.index", listPage{BodyClass: "admin", Products: products})
}

func Create(r *web.Request) *web.Response {
	return web.View("admin.products.form", formPage{BodyClass: "admin"})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Front == nil {
		return web.Invalid("front", "A front image is required.")
	}
	front, err := actions.StoreImage(r, form.Front)
	if err != nil {
		return web.Fail(err)
	}
	back := ""
	if form.Back != nil {
		back, err = actions.StoreImage(r, form.Back)
		if err != nil {
			return web.Fail(err)
		}
	}
	slug, err := actions.UniqueSlug(r, form.Name, 0)
	if err != nil {
		return web.Fail(err)
	}
	product := models.Product{
		Name:        form.Name,
		Slug:        slug,
		Category:    form.Category,
		ColorName:   form.ColorName,
		Description: form.Description,
		Fit:         form.Fit,
		Material:    form.Material,
		PriceKobo:   form.Price * 100,
		FrontImage:  front,
		BackImage:   back,
		Featured:    form.Featured == 1,
		Sort:        100,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		return actions.SyncSizes(ctx, product.ID, stocks(form))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/products").With("status", "Product saved.")
}

func Edit(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	page, err := pageFor(r, product, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.products.form", page)
}

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	front := product.FrontImage
	back := product.BackImage
	if form.Front != nil {
		next, err := actions.StoreImage(r, form.Front)
		if err != nil {
			return web.Fail(err)
		}
		actions.DeleteStored(r, front)
		front = next
	}
	if form.Back != nil {
		next, err := actions.StoreImage(r, form.Back)
		if err != nil {
			return web.Fail(err)
		}
		actions.DeleteStored(r, back)
		back = next
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &product, db.Values{
			"name":        form.Name,
			"category":    form.Category,
			"color_name":  form.ColorName,
			"description": form.Description,
			"fit":         form.Fit,
			"material":    form.Material,
			"price_kobo":  form.Price * 100,
			"front_image": front,
			"back_image":  back,
			"featured":    form.Featured == 1,
		}); err != nil {
			return err
		}
		return actions.SyncSizes(ctx, product.ID, stocks(form))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/products").With("status", "Product updated.")
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	actions.DeleteStored(r, product.FrontImage)
	actions.DeleteStored(r, product.BackImage)
	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/products").With("status", "Product deleted.")
}

func pageFor(r *web.Request, product models.Product, editing bool) (formPage, error) {
	rows, err := model.Query[models.Variant]().WhereEq("product_id", product.ID).Get(r)
	if err != nil {
		return formPage{}, err
	}
	stock := map[string]int64{}
	for _, row := range rows {
		stock[row.Size] = row.Stock
	}
	return formPage{
		BodyClass:  "admin",
		Product:    product,
		PriceNaira: product.PriceKobo / 100,
		StockS:     stock["S"],
		StockM:     stock["M"],
		StockL:     stock["L"],
		StockXL:    stock["XL"],
		Editing:    editing,
	}, nil
}

func stocks(form productForm) map[string]int64 {
	return map[string]int64{"S": form.StockS, "M": form.StockM, "L": form.StockL, "XL": form.StockXL}
}
