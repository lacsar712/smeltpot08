package melt

import (
	"context"
	"sync/atomic"
	"time"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
	}
	// Cancel may have raced the timer expiry: re-check so the cancel path
	// never sets the late/fired flag.
	if ctx.Err() != nil {
		return ctx.Err()
	}
	fired.Store(true)
	return nil
}
