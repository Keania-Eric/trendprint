package actions

import (
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/cart"
	"app/models"
	"app/money"
	"app/services"
)

// Frame is the shop chrome shared with every page.
type Frame struct {
	Name      string
	CartCount int
	Address   string
	Hours     string
	Instagram string
	Email     string
	FreeOver  string
	LoggedIn  bool
	UserName  string
}

// ShopFrame loads the header and footer from settings.
func ShopFrame(r *web.Request, count int) Frame {
	settings, err := Settings(r)
	name := "STORE NAME"
	if svc := services.From(r); svc != nil && svc.StoreName != "" {
		name = svc.StoreName
	}
	frame := Frame{Name: name, CartCount: count, FreeOver: money.Naira(15_000_000, false)}
	if err != nil {
		return frame
	}
	frame.Address = settings.StudioAddress
	frame.Hours = settings.StudioHours
	frame.Instagram = settings.SocialInstagram
	frame.Email = settings.SocialEmail
	if settings.FreeDeliveryOverKobo > 0 {
		frame.FreeOver = money.Naira(settings.FreeDeliveryOverKobo, false)
	}
	if user := models.CurrentUser(r); user != nil {
		frame.LoggedIn = true
		frame.UserName = user.Name
	}
	return frame
}

// Share puts the shop chrome on every view and the store name in the document head.
func Share(r *web.Request, next web.Next) *web.Response {
	frame := ShopFrame(r, cart.Count(r))
	head.Merge(r, head.Head{
		SiteName:      frame.Name,
		TitleTemplate: "%s · " + frame.Name,
	})
	return next(view.Share(r, "shop", frame))
}

// LetterWord resolves the masked word for the letters section.
func LetterWord(settings models.Setting, store string) string {
	if strings.TrimSpace(settings.LetterWord) != "" {
		return settings.LetterWord
	}
	return store
}
