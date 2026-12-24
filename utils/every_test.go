package utils

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestRunEveryStops(t *testing.T) {
	// synctest fails the test when the goroutine is still there at the end.
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		stop := RunEvery(time.Minute, func() { calls++ })

		time.Sleep(3*time.Minute + time.Second)
		stop()
		stop()
		synctest.Wait()
		time.Sleep(3 * time.Minute)

		if calls != 3 {
			t.Errorf("called %d times, want 3", calls)
		}
	})
}
