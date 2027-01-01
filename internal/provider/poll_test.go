package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPoll(t *testing.T) {
	t.Parallel()
	temporary, fatal := errors.New("temporary"), errors.New("fatal")
	isTemporary := func(err error) bool { return errors.Is(err, temporary) }
	run := func(ctx context.Context, results ...error) (int, error) {
		calls := 0
		err := poll(ctx, time.Millisecond, func() (bool, error) {
			err := results[min(calls, len(results)-1)]
			calls++
			return err == nil, ignoreIf(err, isTemporary)
		})
		return calls, err
	}

	t.Run("succeeds after temporary errors", func(t *testing.T) {
		calls, err := run(context.Background(), temporary, temporary, nil)
		require.NoError(t, err)
		require.Equal(t, 3, calls)
	})
	t.Run("stops at other errors", func(t *testing.T) {
		calls, err := run(context.Background(), temporary, fatal)
		require.ErrorIs(t, err, fatal)
		require.Equal(t, 2, calls)
	})
	t.Run("reports the last error after a timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, err := run(ctx, temporary)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorIs(t, err, temporary)
	})
	t.Run("keeps the last error if the timeout interrupts a call", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		calls := 0
		err := poll(ctx, time.Millisecond, func() (bool, error) {
			if calls++; calls == 1 {
				return false, errRetry{temporary}
			}
			cancel()
			return false, ctx.Err()
		})
		require.ErrorIs(t, err, context.Canceled)
		require.ErrorIs(t, err, temporary)
	})
	t.Run("does not report an outdated error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		calls := 0
		err := poll(ctx, time.Millisecond, func() (bool, error) {
			if calls++; calls == 1 {
				return false, errRetry{temporary}
			}
			return false, nil
		})
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.NotErrorIs(t, err, temporary)
	})
}
