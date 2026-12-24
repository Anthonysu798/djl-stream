package utils

import (
	"context"
	"time"
)

// RunEvery calls fn once per interval, in the background, until the returned
// function is called. That function may be called more than once.
func RunEvery(interval time.Duration, fn func()) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fn()
			case <-ctx.Done():
				return
			}
		}
	}()

	return cancel
}
