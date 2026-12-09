package adminsettings

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type settingsForm struct {
	Shipping        int64       `json:"shipping"`
	FreeOver        int64       `json:"free_over"`
	DiscountCode    string      `json:"discount_code"`
	DiscountPercent int64       `json:"discount_percent"`
	LetterKicker    string      `json:"letter_kicker"`
	LetterWord      string      `json:"letter_word"`
	LetterSub       string      `json:"letter_sub"`
	StudioAddress   string      `json:"studio_address"`
	StudioHours     string      `json:"studio_hours"`
	SocialInstagram string      `json:"social_instagram"`
	SocialEmail     string      `json:"social_email"`
	LetterImage     *web.Upload `json:"letter_image"`
}

func (f *settingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Shipping, rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.FreeOver, rule.Min(0), rule.Max(10_000_000)),
		rule.Field(&f.DiscountCode, rule.Max(40)),
		rule.Field(&f.DiscountPercent, rule.Min(0), rule.Max(100)),
		rule.Field(&f.LetterKicker, rule.Max(160)),
		rule.Field(&f.LetterWord, rule.Max(40)),
		rule.Field(&f.LetterSub, rule.Max(240)),
		rule.Field(&f.StudioAddress, rule.Max(180)),
		rule.Field(&f.StudioHours, rule.Max(120)),
		rule.Field(&f.SocialInstagram, rule.Max(180)),
		rule.Field(&f.SocialEmail, rule.Max(180)),
		rule.Field(&f.LetterImage, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(8192)),
	)
}

type page struct {
	BodyClass string
	Setting   models.Setting
	Shipping  int64
	FreeOver  int64
}

func Edit(r *web.Request) *web.Response {
	setting, err := actions.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("admin.settings.edit", page{
		BodyClass: "admin",
		Setting:   setting,
		Shipping:  setting.ShippingKobo / 100,
		FreeOver:  setting.FreeDeliveryOverKobo / 100,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	current, err := model.Query[models.Setting]().OrderBy("id").First(r)
	missing := false
	if err != nil {
		if db.IsNotFound(err) {
			missing = true
		} else {
			return web.Fail(err)
		}
	}
	image := current.LetterImage
	if form.LetterImage != nil {
		next, err := actions.StoreImage(r, form.LetterImage)
		if err != nil {
			return web.Fail(err)
		}
		actions.DeleteStored(r, image)
		image = next
	}
	if image == "" {
		image = "/looks/fabric.jpg"
	}
	values := db.Values{
		"shipping_kobo":           form.Shipping * 100,
		"free_delivery_over_kobo": form.FreeOver * 100,
		"discount_code":           form.DiscountCode,
		"discount_percent":        form.DiscountPercent,
		"letter_kicker":           form.LetterKicker,
		"letter_word":             form.LetterWord,
		"letter_sub":              form.LetterSub,
		"letter_image":            image,
		"studio_address":          form.StudioAddress,
		"studio_hours":            form.StudioHours,
		"social_instagram":        form.SocialInstagram,
		"social_email":            form.SocialEmail,
	}
	if missing {
		setting := models.Setting{
			ShippingKobo:         form.Shipping * 100,
			FreeDeliveryOverKobo: form.FreeOver * 100,
			DiscountCode:         form.DiscountCode,
			DiscountPercent:      form.DiscountPercent,
			LetterKicker:         form.LetterKicker,
			LetterWord:           form.LetterWord,
			LetterSub:            form.LetterSub,
			LetterImage:          image,
			StudioAddress:        form.StudioAddress,
			StudioHours:          form.StudioHours,
			SocialInstagram:      form.SocialInstagram,
			SocialEmail:          form.SocialEmail,
		}
		if err := model.Create(r, &setting); err != nil {
			return web.Fail(err)
		}
	} else if err := model.Update(r, &current, values); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/settings").With("status", "Settings saved.")
}
