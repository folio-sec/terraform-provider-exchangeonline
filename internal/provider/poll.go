package provider

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// errRetry marks an error that poll should report only when it gives up.
type errRetry struct{ error }

func (e errRetry) Unwrap() error { return e.error }

func ignoreIf(err error, condition func(error) bool) error {
	if err != nil && condition(err) {
		return errRetry{err}
	}
	return err
}

// poll calls f until it is done, fails, or ctx ends.
func poll(ctx context.Context, interval time.Duration, f func() (bool, error)) error {
	var last error
	for {
		done, err := f()
		var retry errRetry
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
		if err := wait(ctx, interval); err != nil {
			if last != nil {
				return fmt.Errorf("%w, last error: %w", err, last)
			}
			return err
		}
	}
}

func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("timed out: %w", ctx.Err())
	case <-timer.C:
		return nil
	}
}
