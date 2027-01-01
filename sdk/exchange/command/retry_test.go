package command

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetryDelay(t *testing.T) {
	require.Equal(t, 2*time.Second, retryDelay(2*time.Second, 0, ""))
	require.Equal(t, 16*time.Second, retryDelay(2*time.Second, 3, "soon"))
	require.Equal(t, 1500*time.Millisecond, retryDelay(2*time.Second, 3, "1.5"))
	require.Equal(t, maxRetryAfter, retryDelay(2*time.Second, 0, "86400"))
	require.Equal(t, maxRetryAfter, retryDelay(2*time.Second, 0, "9999999999"), "must not overflow")
}
