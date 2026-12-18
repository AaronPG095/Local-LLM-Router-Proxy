package proxy

import (
	"context"
	"time"
)

const DefaultHedgeDelay = 2500 * time.Millisecond

type hedgeResult[T any] struct {
	value      T
	err        error
	fromBackup bool
}

// ExecuteHedged runs primary first and starts backup after hedgeDelay, or
// immediately if primary fails. It returns the first successful result.
func ExecuteHedged[T any](ctx context.Context, hedgeDelay time.Duration, primary func(context.Context) (T, error), backup func(context.Context) (T, error)) (T, bool, error) {
	var zero T
	if hedgeDelay <= 0 {
		hedgeDelay = DefaultHedgeDelay
	}
	if backup == nil {
		value, err := primary(ctx)
		return value, false, err
	}

	pCtx, cancelPrimary := context.WithCancel(ctx)
	bCtx, cancelBackup := context.WithCancel(ctx)
	defer cancelPrimary()
	defer cancelBackup()

	ch := make(chan hedgeResult[T], 2)
	go func() {
		value, err := primary(pCtx)
		ch <- hedgeResult[T]{value: value, err: err}
	}()

	timer := time.NewTimer(hedgeDelay)
	defer timer.Stop()
	backupStarted := false
	launchBackup := func() {
		backupStarted = true
		go func() {
			value, err := backup(bCtx)
			ch <- hedgeResult[T]{value: value, err: err, fromBackup: true}
		}()
	}

	for {
		select {
		case result := <-ch:
			if result.err == nil {
				if result.fromBackup {
					cancelPrimary()
					return result.value, true, nil
				}
				cancelBackup()
				return result.value, backupStarted, nil
			}
			if !backupStarted {
				launchBackup()
			}
			if backupStarted {
				// Once backup has started, both attempts must finish before an
				// all-error result can be returned.
				select {
				case other := <-ch:
					if other.err == nil {
						if other.fromBackup {
							cancelPrimary()
							return other.value, true, nil
						}
						cancelBackup()
						return other.value, true, nil
					}
					return zero, true, other.err
				case <-ctx.Done():
					return zero, backupStarted, ctx.Err()
				}
			}
		case <-timer.C:
			if !backupStarted {
				launchBackup()
			}
		case <-ctx.Done():
			return zero, backupStarted, ctx.Err()
		}
	}
}
