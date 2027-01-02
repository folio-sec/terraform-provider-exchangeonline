// Package poll waits for changes that become visible only after some time.
package poll

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// retryError marks an error that Until should report only when it gives up.
type retryError struct{ error }

func (e retryError) Unwrap() error { return e.error }

// RetryIf makes Until continue after an error that meets the condition.
func RetryIf(err error, condition func(error) bool) error {
	if err != nil && condition(err) {
		return retryError{err}
	}
	return err
}

// Until calls f until it is done, fails, or ctx ends.
func Until(ctx context.Context, interval time.Duration, f func() (bool, error)) error {
	var last error
	for {
		done, err := f()
		var retry retryError
		switch {
		case errors.As(err, &retry):
			last = retry.error
		case err != nil && ctx.Err() != nil && last != nil:
			return fmt.Errorf("%w, last error: %w", err, last)
		case err != nil:
			return err
		case done:
			return nil
		default:
			last = nil
		}
		if err := Wait(ctx, interval); err != nil {
			if last != nil {
				return fmt.Errorf("%w, last error: %w", err, last)
			}
			return err
		}
	}
}

func Wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("timed out: %w", ctx.Err())
	case <-timer.C:
		return nil
	}
}
