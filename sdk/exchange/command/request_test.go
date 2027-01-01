package command_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
)

type reply struct {
	status int
	body   string
}

type transport struct {
	replies []reply
	calls   int
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	a := t.replies[min(t.calls, len(t.replies)-1)]
	t.calls++
	return &http.Response{StatusCode: a.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(a.body)), Request: r}, nil
}

func invoke(t *testing.T, cmdlet string, replies ...reply) (*command.Result[map[string]any], int, error) {
	t.Helper()
	rt := &transport{replies: replies}
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: rt})
	require.NoError(t, err)
	result, err := command.Invoke[struct{}, map[string]any](context.Background(), client.CommandClient, cmdlet, struct{}{})
	return result, rt.calls, err
}

const notFound = `{"error":{"code":"NotFound","message":"Error executing cmdlet","details":[{"code":"Context","message":"Ex6F9304|Microsoft.Exchange.Configuration.Tasks.ManagementObjectNotFoundException|couldn't be found"}]}}`

func TestRequest_ignoresResponse(t *testing.T) {
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: &transport{replies: []reply{{200, `{"value":[]}`}}}})
	require.NoError(t, err)
	require.NoError(t, client.CommandClient.Request(context.Background(), http.MethodPost, struct{}{}, nil))
}

func TestInvoke(t *testing.T) {
	ok := reply{200, `{"value":[{"a":1}],"@adminapi.warnings":["careful"]}`}

	t.Run("returns values and warnings", func(t *testing.T) {
		result, _, err := invoke(t, "Get-X", ok)
		require.NoError(t, err)
		require.Len(t, result.Value, 1)
		require.Equal(t, []string{"careful"}, result.Warnings)
	})
	t.Run("parses cmdlet errors", func(t *testing.T) {
		_, calls, err := invoke(t, "Get-X", reply{404, notFound})
		require.True(t, command.IsNotFound(err))
		require.Equal(t, 1, calls)
		var apiErr *command.APIError
		require.True(t, errors.As(err, &apiErr))
		require.Equal(t, "couldn't be found", apiErr.Message)
	})
	t.Run("a 404 of a gateway is not a missing object", func(t *testing.T) {
		_, _, err := invoke(t, "Get-X", reply{404, "\x00\x00"})
		require.Error(t, err)
		require.False(t, command.IsNotFound(err))
	})
	t.Run("retries transient errors of idempotent cmdlets", func(t *testing.T) {
		_, calls, err := invoke(t, "Set-X", reply{503, ""}, reply{504, ""}, ok)
		require.NoError(t, err)
		require.Equal(t, 3, calls)
	})
	t.Run("does not repeat a creation that may have worked", func(t *testing.T) {
		_, calls, err := invoke(t, "New-X", reply{503, ""}, ok)
		require.Error(t, err)
		require.Equal(t, 1, calls)
	})
	t.Run("retries a throttled creation", func(t *testing.T) {
		_, calls, err := invoke(t, "New-X", reply{429, ""}, ok)
		require.NoError(t, err)
		require.Equal(t, 2, calls)
	})
	t.Run("does not retry other server errors and stops eventually", func(t *testing.T) {
		_, calls, err := invoke(t, "Set-X", reply{500, "boom"})
		require.Error(t, err)
		require.Equal(t, 1, calls)
		_, calls, err = invoke(t, "Set-X", reply{503, ""})
		require.Error(t, err)
		require.Equal(t, 6, calls)
	})
	t.Run("rejects partial results", func(t *testing.T) {
		_, _, err := invoke(t, "Get-X", reply{200, `{"value":[{}],"@odata.nextLink":"https://example.com"}`})
		require.ErrorContains(t, err, "more than one page")
	})
}
