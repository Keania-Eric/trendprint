package services

import (
	"context"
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
		AdminPassword:  env.String("ADMIN_PASSWORD", ""),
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

// PaystackReady reports whether a secret key is configured.
func (s *Services) PaystackReady() bool {
	return s != nil && s.PaystackSecret != ""
}
