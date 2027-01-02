package command_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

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
	t.Run("retries the known transient exceptions", func(t *testing.T) {
		for _, name := range []string{"DCOverloadedException", "SuitabilityDirectoryException", "ServerInMMException", "ADServerSettingsChangedException", "StorageTransientException"} {
			transient := reply{500, `{"error":{"message":"Error","details":[{"message":"|Microsoft.Exchange.Data.` + name + `|busy"}]}}`}
			_, calls, err := invoke(t, "Get-X", transient, ok)
			require.NoError(t, err, name)
			require.Equal(t, 2, calls, name)
			_, _, err = invoke(t, "New-X", transient, ok)
			require.Error(t, err, name)
		}
	})
	t.Run("rejects partial results", func(t *testing.T) {
		_, _, err := invoke(t, "Get-X", reply{200, `{"value":[{}],"@odata.nextLink":"https://example.com"}`})
		require.ErrorContains(t, err, "more than one page")
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestInvoke_request(t *testing.T) {
	var request *http.Request
	var body string
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(r.Body)
		request, body = r, string(data)
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{}`))}, err
	})})
	require.NoError(t, err)
	_, err = command.Invoke[map[string]any, struct{}](context.Background(), client.CommandClient, "Get-X", map[string]any{"Identity": "a"})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, request.Method)
	require.Equal(t, exchange.TestInvokeCommandURL, request.URL.String())
	require.Equal(t, "Bearer test-token", request.Header.Get("Authorization"))
	require.NotEmpty(t, request.Header.Get("X-AnchorMailbox"))
	require.JSONEq(t, `{"CmdletInput":{"CmdletName":"Get-X","Parameters":{"Identity":"a"}}}`, body)
}

func TestInvoke_connectionErrors(t *testing.T) {
	// A connection timeout is a context.DeadlineExceeded as well, although the context is still valid.
	for _, failure := range []error{io.ErrUnexpectedEOF, context.DeadlineExceeded} {
		testConnectionError(t, failure)
	}
}

func testConnectionError(t *testing.T, failure error) {
	t.Helper()
	for cmdlet, want := range map[string]int{"Get-X": 2, "Set-X": 2, "New-X": 1, "Remove-X": 1} {
		calls := 0
		client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			if calls++; calls == 1 {
				return nil, failure
			}
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"value":[]}`))}, nil
		})})
		require.NoError(t, err)
		_, err = command.Invoke[struct{}, struct{}](context.Background(), client.CommandClient, cmdlet, struct{}{})
		require.Equal(t, want == 2, err == nil, cmdlet)
		require.Equal(t, want, calls, cmdlet)
	}
}

func TestInvoke_stopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		cancel()
		return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"60"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})})
	require.NoError(t, err)
	_, err = command.Invoke[struct{}, struct{}](ctx, client.CommandClient, "Get-X", struct{}{})
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 1, calls)
	var apiErr *command.APIError
	require.ErrorAs(t, err, &apiErr, "the reason for waiting is kept")
	require.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (brokenBody) Close() error             { return nil }

func TestInvoke_interruptedResponse(t *testing.T) {
	calls := 0
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		if calls++; calls == 1 {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: brokenBody{}}, nil
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"value":[{}]}`))}, nil
	})})
	require.NoError(t, err)
	result, err := command.Invoke[struct{}, struct{}](context.Background(), client.CommandClient, "Get-X", struct{}{})
	require.NoError(t, err)
	require.Len(t, result.Value, 1)
}

func TestInvoke_retryAfter(t *testing.T) {
	calls := 0
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		if calls++; calls == 1 {
			return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"1"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
	})})
	require.NoError(t, err)
	start := time.Now()
	_, err = command.Invoke[struct{}, struct{}](context.Background(), client.CommandClient, "Get-X", struct{}{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, time.Since(start), time.Second)
}

type countingAuthorizer struct{ tokens int }

func (a *countingAuthorizer) Token(context.Context, *http.Request) (*oauth2.Token, error) {
	a.tokens++
	return &oauth2.Token{AccessToken: strconv.Itoa(a.tokens)}, nil
}

func (a *countingAuthorizer) AuxiliaryTokens(context.Context, *http.Request) ([]*oauth2.Token, error) {
	return nil, nil
}

// A retry sends the whole body again, with a token that is still valid.
func TestInvoke_repeatedRequest(t *testing.T) {
	var bodies, tokens []string
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(r.Body)
		bodies, tokens = append(bodies, string(data)), append(tokens, r.Header.Get("Authorization"))
		return &http.Response{StatusCode: 503, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("busy"))}, err
	})}
	baseURL, err := url.Parse(exchange.TestInvokeCommandURL)
	require.NoError(t, err)
	client, err := command.NewClient("", auth.Credentials{}, environments.NewApiEndpoint("test", exchange.TestInvokeCommandURL, nil), nil,
		command.WithHttpClient(httpClient), command.WithAuthorizer(&countingAuthorizer{}), command.WithBaseURL(baseURL), command.WithRetryBaseDelay(time.Millisecond))
	require.NoError(t, err)

	_, err = command.Invoke[map[string]any, struct{}](context.Background(), client, "Set-X", map[string]any{"Identity": "a"})
	var apiErr *command.APIError
	require.ErrorAs(t, err, &apiErr, "the last error is returned")
	require.Equal(t, http.StatusServiceUnavailable, apiErr.StatusCode)
	require.Equal(t, []string{"Bearer 1", "Bearer 2", "Bearer 3", "Bearer 4", "Bearer 5", "Bearer 6"}, tokens)
	for _, body := range bodies {
		require.JSONEq(t, `{"CmdletInput":{"CmdletName":"Set-X","Parameters":{"Identity":"a"}}}`, body)
	}
}

func TestInvoke_canceledRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		cancel()
		return nil, io.ErrUnexpectedEOF
	})})
	require.NoError(t, err)
	_, err = command.Invoke[struct{}, struct{}](ctx, client.CommandClient, "Get-X", struct{}{})
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 1, calls)
}
