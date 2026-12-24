package main

import (
	"context"
	"testing"
	"time"
)

// A webhook that doesn't answer must not cost the end of the recording.
func TestFinishGivesEachItsOwnTime(t *testing.T) {
	finished := false
	started := time.Now()
	finish(t.Context(), 200*time.Millisecond,
		func(ctx context.Context) { <-ctx.Done() },
		func(ctx context.Context) {
			select {
			case <-ctx.Done():
			case <-time.After(50 * time.Millisecond):
				finished = true
			}
		},
	)
	if !finished {
		t.Error("the second service had no time left")
	}
	if took := time.Since(started); took > 380*time.Millisecond {
		t.Errorf("stopping took %s, longer than one limit", took)
	}
}
