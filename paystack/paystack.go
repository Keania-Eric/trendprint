// Package paystack talks to Paystack's transaction API.
// The same host is used for test and live keys; test mode is the key itself.
package paystack

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/httpclient"
)

// Charge is a verified or webhooked Paystack charge.
type Charge struct {
	Reference string
	Status    string
	Amount    int64
	Currency  string
}

// InitializeRequest is what we send to start a checkout.
type InitializeRequest struct {
	Email       string
	Amount      int64
	Reference   string
	CallbackURL string
	Metadata    map[string]any
}

type envelope struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AuthorizationURL string `json:"authorization_url"`
		Reference        string `json:"reference"`
		Status           string `json:"status"`
		Amount           int64  `json:"amount"`
		Currency         string `json:"currency"`
	} `json:"data"`
}

// Initialize creates a transaction and returns the URL the browser should open.
func Initialize(ctx context.Context, client *httpclient.Client, req InitializeRequest) (string, error) {
	if client == nil {
		return "", fmt.Errorf("paystack is not configured")
	}
	res, err := client.JSON(map[string]any{
		"email":        req.Email,
		"amount":       req.Amount,
		"currency":     "NGN",
		"reference":    req.Reference,
		"callback_url": req.CallbackURL,
		"metadata":     req.Metadata,
	}).Post(ctx, "/transaction/initialize")
	if err != nil {
		return "", err
	}
	body, err := res.JSON[envelope]()
	if err != nil {
		return "", err
	}
	if !res.Successful() || !body.Status || body.Data.AuthorizationURL == "" {
		if body.Message == "" {
			body.Message = "Paystack did not start the payment."
		}
		return "", fmt.Errorf("%s", body.Message)
	}
	if err := allowedCheckout(body.Data.AuthorizationURL); err != nil {
		return "", err
	}
	return body.Data.AuthorizationURL, nil
}

func allowedCheckout(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("paystack returned an invalid checkout url")
	}
	host := strings.ToLower(u.Host)
	if u.Scheme != "https" || (host != "checkout.paystack.com" && host != "checkout.paystack.co") {
		return fmt.Errorf("paystack returned an unexpected checkout url")
	}
	return nil
}

// Verify loads a transaction by the reference we created.
func Verify(ctx context.Context, client *httpclient.Client, reference string) (Charge, error) {
	if client == nil {
		return Charge{}, fmt.Errorf("paystack is not configured")
	}
	res, err := client.URLParameters("reference", reference).Get(ctx, "/transaction/verify/{reference}")
	if err != nil {
		return Charge{}, err
	}
	body, err := res.JSON[envelope]()
	if err != nil {
		return Charge{}, err
	}
	if !res.Successful() || !body.Status {
		if body.Message == "" {
			body.Message = "Paystack could not verify the payment."
		}
		return Charge{}, fmt.Errorf("%s", body.Message)
	}
	return Charge{
		Reference: body.Data.Reference,
		Status:    body.Data.Status,
		Amount:    body.Data.Amount,
		Currency:  body.Data.Currency,
	}, nil
}

// ValidSignature reports whether header is the hex HMAC-SHA512 of body.
func ValidSignature(secret, header string, body []byte) bool {
	if secret == "" || header == "" {
		return false
	}
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(body)
	expected := mac.Sum(nil)
	got, err := hex.DecodeString(strings.TrimSpace(header))
	if err != nil {
		return false
	}
	return hmac.Equal(expected, got)
}
