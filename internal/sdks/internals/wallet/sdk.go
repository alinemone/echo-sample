// Package wallet is the template's example internal SDK — copy this package
// layout (sdk.go / requests.go / resources.go / errors.go) for every
// internal service your service calls.
package wallet

import (
	"context"
	"fmt"
	"net/http"

	"github.com/basalam/backbone-httpclient-go"
	"github.com/go-resty/resty/v2"
)

// SDK talks to the wallet microservice.
type SDK struct {
	httpclient.SDKBase
}

// Config for the wallet SDK.
type Config struct {
	BaseURL      string
	ClientSecret string
	ServiceName  string
	Debug        bool
}

// New builds the SDK over the shared retrying HTTP client.
func New(cfg Config) *SDK {
	client := httpclient.New(httpclient.Config{
		BaseURL:     cfg.BaseURL,
		ServiceName: cfg.ServiceName,
		Headers:     map[string]string{"X-Client-Secret": cfg.ClientSecret},
		Debug:       cfg.Debug,
	})
	s := &SDK{httpclient.SDKBase{Client: client}}
	s.ErrorMapper = s.mapError
	return s
}

// GetBalance fetches a user's wallet balance.
func (s *SDK) GetBalance(ctx context.Context, userID int64) (*Balance, error) {
	var out Balance
	err := s.DoJSON(ctx, http.MethodGet, fmt.Sprintf("/v1/balances/%d", userID), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Withdraw charges the user's wallet.
func (s *SDK) Withdraw(ctx context.Context, in WithdrawRequest) (*Balance, error) {
	var out Balance
	err := s.DoJSON(ctx, http.MethodPost, "/v1/withdrawals", in, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// mapError converts wallet's known error statuses into typed errors so
// callers can branch with errors.Is instead of inspecting status codes.
func (s *SDK) mapError(resp *resty.Response) error {
	switch resp.StatusCode() {
	case http.StatusPaymentRequired, http.StatusUnprocessableEntity:
		return ErrInsufficientBalance
	case http.StatusNotFound:
		return ErrWalletNotFound
	default:
		return &httpclient.RemoteError{
			Service: "wallet",
			Method:  resp.Request.Method,
			Path:    resp.Request.URL,
			Status:  resp.StatusCode(),
			Body:    resp.Body(),
		}
	}
}
