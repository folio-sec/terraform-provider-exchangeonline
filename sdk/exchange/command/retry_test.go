package command

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBackoff(t *testing.T) {
	for name, tt := range map[string]struct {
		attempt    int
		status     int
		retryAfter string
		want       time.Duration
	}{
		"first":                    {0, 502, "", 2 * time.Second},
		"exponential":              {3, 502, "", 16 * time.Second},
		"limited":                  {20, 502, "", maxRetryDelay},
		"throttled":                {3, 429, "7", 7 * time.Second},
		"unavailable":              {3, 503, "7", 7 * time.Second},
		"invalid Retry-After":      {3, 429, "soon", 16 * time.Second},
		"long Retry-After":         {0, 429, "86400", maxRetryDelay},
		"Retry-After that wraps":   {0, 429, "9999999999", maxRetryDelay},
		"Retry-After without need": {0, 429, "0", 0},
	} {
		t.Run(name, func(t *testing.T) {
			response := &http.Response{StatusCode: tt.status, Header: http.Header{"Retry-After": {tt.retryAfter}}}
			require.Equal(t, tt.want, backoff(defaultRetryBaseDelay, maxRetryDelay, tt.attempt, response))
		})
	}
	require.Equal(t, 4*time.Second, backoff(defaultRetryBaseDelay, maxRetryDelay, 1, nil), "connection error")
}
