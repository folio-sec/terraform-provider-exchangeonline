package command

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	maxRetries            = 5
	defaultRetryBaseDelay = 2 * time.Second
	maxRetryAfter         = 5 * time.Minute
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
	var transportErr transportError
	if errors.As(err, &transportErr) {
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

func retryDelay(base time.Duration, attempt int, retryAfter string) time.Duration {
	if seconds, err := strconv.ParseFloat(retryAfter, 64); err == nil && seconds > 0 {
		return time.Duration(min(seconds, maxRetryAfter.Seconds()) * float64(time.Second))
	}
	return base << attempt
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
