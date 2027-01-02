package command

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

const (
	maxRetries            = 5
	defaultRetryBaseDelay = 2 * time.Second
	maxRetryDelay         = 5 * time.Minute
)

// retryableExceptions are the transient exceptions that the official
// ExchangeOnlineManagement module also retries.
var retryableExceptions = []string{
	"DCOverloadedException",
	"SuitabilityDirectoryException",
	"ServerInMMException",
	"ADServerSettingsChangedException",
	"StorageTransientException",
}

type cmdletNamer interface {
	cmdletName() string
}

// isIdempotent reports whether a cmdlet can be repeated safely when it is
// unknown whether the previous attempt took effect.
func isIdempotent(payload any) bool {
	n, ok := payload.(cmdletNamer)
	if !ok {
		return false
	}
	return strings.HasPrefix(n.cmdletName(), "Get-") || strings.HasPrefix(n.cmdletName(), "Set-")
}

// transportError marks errors without a response, where it is unknown whether the cmdlet ran.
type transportError struct{ error }

func (e transportError) Unwrap() error { return e.error }

// shouldRetry decides whether the error is transient. A throttled request was
// not executed, so it is retried for every cmdlet.
func shouldRetry(err error, idempotent bool) bool {
	if _, ok := errors.AsType[transportError](err); ok {
		return idempotent
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.StatusCode == http.StatusTooManyRequests {
		return true
	}
	if !idempotent {
		return false
	}
	switch apiErr.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	for _, name := range retryableExceptions {
		if strings.Contains(apiErr.ExceptionType, name) || strings.Contains(apiErr.Message, name) {
			return true
		}
	}
	return false
}

// backoff limits the delay of the library, which accepts any Retry-After. A very
// large value overflows there and becomes negative. Zero would use up all
// attempts at once, so the normal delay is used instead.
func backoff(minDelay, maxDelay time.Duration, attempt int, resp *http.Response) time.Duration {
	delay := retryablehttp.DefaultBackoff(minDelay, maxDelay, attempt, resp)
	if delay < 0 {
		return maxDelay
	}
	if delay == 0 {
		return retryablehttp.DefaultBackoff(minDelay, maxDelay, attempt, nil)
	}
	return min(delay, maxDelay)
}

// doWithRetry returns the body of the successful response.
func (c *Client) doWithRetry(request *http.Request, idempotent bool) ([]byte, error) {
	ctx := request.Context()
	retryable, err := retryablehttp.FromRequest(request)
	if err != nil {
		return nil, fmt.Errorf("retryablehttp.FromRequest(): %w", err)
	}

	var body []byte
	var last error
	// The library closes idle connections after an error, also after an expected one
	// such as 404. That only costs a new connection.
	client := &retryablehttp.Client{
		HTTPClient:   c.httpClient,
		RetryMax:     maxRetries,
		RetryWaitMin: c.retryBaseDelay,
		RetryWaitMax: maxRetryDelay,
		Backoff:      backoff,
		ErrorHandler: retryablehttp.PassthroughErrorHandler,
		// The default policy does not know which cmdlets can be repeated, and that
		// Exchange Online reports transient errors in the body of a 500 response.
		CheckRetry: func(_ context.Context, response *http.Response, err error) (bool, error) {
			body, last = readResponse(response, err)
			var noResponse transportError
			if errors.As(last, &noResponse) && ctx.Err() != nil {
				last = ctx.Err()
				return false, last
			}
			return shouldRetry(last, idempotent), last
		},
		// The token can expire during a long delay.
		PrepareRetry: func(r *http.Request) error {
			authorizer, err := c.Authorizer(ctx)
			if err != nil {
				return fmt.Errorf("c.Authorizer(): %w", err)
			}
			token, err := authorizer.Token(ctx, r)
			if err != nil {
				return fmt.Errorf("authorizer.Token(): %w", err)
			}
			r.Header = r.Header.Clone()
			token.SetAuthHeader(r)
			return nil
		},
	}

	response, err := client.Do(retryable)
	if response != nil {
		defer func() { _ = response.Body.Close() }()
	}
	if err != nil {
		if last != nil && !errors.Is(err, last) {
			// The delay was interrupted. The library does not report why it was waiting.
			return nil, fmt.Errorf("%w (last error: %w)", err, last)
		}
		return nil, fmt.Errorf("retryablehttp.Client.Do(): %w", err)
	}
	return body, nil
}

func readResponse(response *http.Response, err error) ([]byte, error) {
	if err != nil {
		return nil, transportError{fmt.Errorf("http.Client.Do(): %w", err)}
	}
	body, err := io.ReadAll(response.Body)
	if response.StatusCode >= http.StatusBadRequest {
		return nil, newAPIError(response, body)
	}
	if err != nil {
		return nil, transportError{fmt.Errorf("io.ReadAll(): %w", err)}
	}
	return body, nil
}
