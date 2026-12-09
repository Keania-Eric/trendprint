package services

import (
	"context"
	"log"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// Services are the dependencies handlers share.
type Services struct {
	StoreName      string
	AdminPassword  string
	AppURL         string
	PaystackSecret string
	PaystackPublic string
	Paystack       *httpclient.Client
}

// New wires services once at startup. Secrets stay empty until they are used.
func New(env *config.Env, app *laravel.App) Services {
	secret := env.String("PAYSTACK_SECRET_KEY", "")
	name := strings.TrimSpace(env.String("STORE_NAME", ""))
	if name == "" {
		name = env.String("APP_NAME", "STORE NAME")
	}
	base := strings.TrimRight(env.String("APP_URL", "http://127.0.0.1:8000"), "/")
	paystackURL := strings.TrimRight(env.String("PAYSTACK_BASE_URL", "https://api.paystack.co"), "/")
	client := httpclient.BaseURL(paystackURL).
		Token(secret).
		AcceptJSON().
		Timeout(20 * time.Second)
	return Services{
		StoreName:      name,
		AdminPassword:  adminPassword(env),
		AppURL:         base,
		PaystackSecret: secret,
		PaystackPublic: env.String("PAYSTACK_PUBLIC_KEY", ""),
		Paystack:       client,
	}
}

// From returns the services for this request or job.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// adminPassword reads ADMIN_PASSWORD. Production refuses an empty value
// and the example string "changeme", so a public deploy cannot boot an admin
// session with a password that shipped in the repository.
func adminPassword(env *config.Env) string {
	password := strings.TrimSpace(env.String("ADMIN_PASSWORD", ""))
	production := strings.EqualFold(env.String("APP_ENV", "production"), "production")
	if production && (password == "" || strings.EqualFold(password, "changeme")) {
		log.Print("ADMIN_PASSWORD must be set to a unique secret when APP_ENV=production; admin login is disabled")
		return ""
	}
	return password
}

// PaystackReady reports whether a secret key is configured.
func (s *Services) PaystackReady() bool {
	return s != nil && s.PaystackSecret != ""
}
