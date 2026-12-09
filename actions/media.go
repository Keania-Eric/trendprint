package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// Slug makes a URL slug from a product name.
func Slug(name string) string {
	return slug(name)
}

func slug(name string) string {
	var b []byte
	dash := false
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			b = append(b, byte(r-'A'+'a'))
			dash = false
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b = append(b, byte(r))
			dash = false
		default:
			if !dash && len(b) > 0 {
				b = append(b, '-')
				dash = true
			}
		}
	}
	for len(b) > 0 && b[len(b)-1] == '-' {
		b = b[:len(b)-1]
	}
	if len(b) == 0 {
		return "piece"
	}
	return string(b)
}

// UniqueSlug returns a slug that is not already used by another product.
func UniqueSlug(ctx context.Context, name string, ignoreID int64) (string, error) {
	base := slug(name)
	candidate := base
	for n := 2; n < 50; n++ {
		existing, err := model.Query[models.Product]().WhereEq("slug", candidate).First(ctx)
		if db.IsNotFound(err) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
		if existing.ID == ignoreID {
			return candidate, nil
		}
		candidate = base + "-" + itoa(n)
	}
	return candidate, nil
}

// StoreImage saves an upload on the public disk and returns its URL path.
func StoreImage(ctx context.Context, upload *web.Upload) (string, error) {
	path, err := upload.Store(ctx, storage.Use("public"), "products")
	if err != nil {
		return "", err
	}
	return "/storage/" + path, nil
}

// DeleteStored removes a file previously saved on the public disk.
func DeleteStored(ctx context.Context, urlPath string) {
	const prefix = "/storage/"
	if len(urlPath) <= len(prefix) || urlPath[:len(prefix)] != prefix {
		return
	}
	_ = storage.Use("public").Delete(ctx, urlPath[len(prefix):])
}

// SyncSizes replaces the four size rows for a product.
func SyncSizes(ctx context.Context, productID int64, stock map[string]int64) error {
	if _, err := db.Exec(ctx, "delete from variants where product_id = ?", productID); err != nil {
		return err
	}
	for _, size := range models.Sizes {
		if err := model.Create(ctx, &models.Variant{
			ProductID: productID,
			Size:      size,
			Stock:     stock[size],
		}); err != nil {
			return err
		}
	}
	return nil
}
