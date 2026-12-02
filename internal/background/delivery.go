// Package background runs durable delivery queues owned by game modules.
package background

import (
	"context"
	"gotest/internal/observability"
	"log/slog"
	"time"
)

// Deliver processes available rows without delay, then waits for more work.
// Individual attempts are bounded so process shutdown can drain gracefully.
func Deliver(ctx context.Context, next func(context.Context) (bool, error), logger *slog.Logger, failureMessage string) {
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
		worked, err := next(attempt)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			logger.LogAttrs(ctx, slog.LevelWarn, failureMessage, observability.ErrorAttrs(err)...)
		}
		if worked && err == nil {
			continue
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
