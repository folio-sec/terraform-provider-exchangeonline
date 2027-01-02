package endpoint_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/endpoint"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestComplianceEndpointManager(t *testing.T) {
	calls := 0
	status, location, failure := http.StatusFound, "", errors.New("connection reset")
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if failure != nil {
			return nil, failure
		}
		require.Equal(t, "https://ps.compliance.example.com/adminapi/v1.0/tenant", r.URL.String())
		require.Equal(t, "Bearer token", r.Header.Get("Authorization"))
		return &http.Response{StatusCode: status, Header: http.Header{"Location": {location}}, Body: io.NopCloser(strings.NewReader("body"))}, nil
	})}
	manager, err := endpoint.NewComplianceEndpointManager("tenant", "anchor",
		environments.NewApiEndpoint("Compliance", "https://ps.compliance.example.com", nil), endpoint.WithHttpClient(client))
	require.NoError(t, err)

	_, err = manager.GetApiEndpoint(context.Background(), "token")
	require.ErrorContains(t, err, "connection reset")

	// A response without a location must not be cached.
	failure = nil
	_, err = manager.GetApiEndpoint(context.Background(), "token")
	require.ErrorContains(t, err, "invalid location header")
	for _, location = range []string{"https://login.example.com", "https://ps.compliance.example.com", "https://evilps.compliance.example.com", "https://a.ps.compliance.example.com.evil.example"} {
		_, err = manager.GetApiEndpoint(context.Background(), "token")
		require.ErrorContains(t, err, "invalid location header", location)
	}
	status, location = http.StatusOK, "https://jpn01b.ps.compliance.example.com"
	_, err = manager.GetApiEndpoint(context.Background(), "token")
	require.ErrorContains(t, err, "invalid location header")
	status = http.StatusFound

	location = "https://jpn01b.ps.compliance.example.com/adminapi/v1.0/tenant"
	for range 2 {
		got, err := manager.GetApiEndpoint(context.Background(), "token")
		require.NoError(t, err)
		require.Equal(t, "https://jpn01b.ps.compliance.example.com", got)
	}
	require.Equal(t, 8, calls)
	require.Nil(t, client.CheckRedirect)
}
