package command

import (
	"net/http"
	"net/url"
	"time"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
)

// ClientOption allows setting custom parameters during construction.
type ClientOption func(*Client)

type HttpRequestDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// WithHttpClient allows overriding the default http.Client, which is
// automatically created using http.Client. This is useful for tests.
func WithHttpClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithAuthorizer allows pre-setting an authorizer, bypassing the default
// credential-based auth flow. Primarily used for testing.
func WithAuthorizer(authorizer auth.Authorizer) ClientOption {
	return func(c *Client) {
		c.authorizer = authorizer
	}
}

// WithBaseURL allows pre-setting the base URL, bypassing the endpoint
// resolution flow. Primarily used for testing.
func WithBaseURL(baseURL *url.URL) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithRetryBaseDelay overrides the first retry delay. Primarily used for testing.
func WithRetryBaseDelay(d time.Duration) ClientOption {
	return func(c *Client) {
		c.retryBaseDelay = d
	}
}
