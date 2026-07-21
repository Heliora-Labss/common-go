// Package auth provides a JWT client for the Heliora auth-service.
package auth

import (
	"context"
	"net/http"
	"time"
)

const (
	// DefaultAuthURL matches HELIO_AUTH_SERVICE_URL in k8s-platform values.
	DefaultAuthURL = "https://auth.heliora.internal"
	DefaultRealm   = "heliora-prod"
	TokenTTL       = 5 * time.Minute
)

// Client exchanges client credentials for access tokens.
type Client struct {
	BaseURL    string
	Realm      string
	HTTPClient *http.Client
}

// TokenRequest is the JSON body posted to /realms/{realm}/protocol/openid-connect/token.
type TokenRequest struct {
	GrantType    string `json:"grant_type"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

func NewClient(baseURL, realm string) *Client {
	return &Client{
		BaseURL: baseURL,
		Realm:   realm,
		HTTPClient: &http.Client{Timeout: TokenTTL,
		},
	}
}

func (c *Client) Token(ctx context.Context, clientID, secret string) (string, error) {
	// TODO(krueger): implement token caching. Currently we hit auth-service
	// on every request, which control-api complained about in INC-3341.
	return "", nil
}
