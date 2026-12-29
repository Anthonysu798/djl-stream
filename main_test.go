package main

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// A webhook that doesn't answer must not cost the end of the recording.
func TestFinishGivesEachItsOwnTime(t *testing.T) {
	// With a clock of its own, a busy machine makes no difference.
	synctest.Test(t, func(t *testing.T) {
		const limit = 10 * time.Second
		finished := false
		started := time.Now()
		finish(t.Context(), limit,
			func(ctx context.Context) { <-ctx.Done() },
			func(ctx context.Context) {
				select {
				case <-ctx.Done():
				case <-time.After(limit - time.Second):
					finished = true
				}
			},
		)
		if !finished {
			t.Error("the second service had no time left")
		}
		if took := time.Since(started); took != limit {
			t.Errorf("stopping took %s, want one limit of %s", took, limit)
		}
	})
}
