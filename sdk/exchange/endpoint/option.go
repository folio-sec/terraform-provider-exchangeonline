package endpoint

import "net/http"

// ComplianceEndpointManagerOption allows setting custom parameters during construction.
type ComplianceEndpointManagerOption func(*ComplianceEndpointManager)

// WithHttpClient allows overriding the default http.Client, which is
// automatically created using http.Client. This is useful for tests.
func WithHttpClient(httpClient *http.Client) ComplianceEndpointManagerOption {
	return func(c *ComplianceEndpointManager) {
		c.httpClient = httpClient
	}
}
