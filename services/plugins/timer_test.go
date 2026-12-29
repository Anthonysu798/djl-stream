package plugins

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// fireCounter builds a TimerHub whose resolve records each fire and returns nil
// (so the callOnEvent path is skipped — we only assert that timers fire on
// schedule).
func fireCounter() (*TimerHub, *int64) {
	var n int64
	h := NewTimerHub(func(slug string) *Loaded {
		atomic.AddInt64(&n, 1)
		return nil
	})
	return h, &n
}

// timerTest runs a test with a clock of its own, so that it is about when timers
// fire and not about how busy the machine is. after lets time pass, and says how
// often timers have fired by then.
func timerTest(t *testing.T, test func(t *testing.T, h *TimerHub, after func(time.Duration) int64)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		h, n := fireCounter()
		test(t, h, func(wait time.Duration) int64 {
			time.Sleep(wait)
			synctest.Wait()
			return atomic.LoadInt64(n)
		})
	})
}

func TestTimerHubFiresOnceThenRemoves(t *testing.T) {
	timerTest(t, func(t *testing.T, h *TimerHub, after func(time.Duration) int64) {
		if !h.Schedule("p", 1, 200, false) {
			t.Fatal("schedule should succeed")
		}
		if got := after(199 * time.Millisecond); got != 0 {
			t.Fatalf("fired %d times before its time", got)
		}
		if got := after(time.Hour); got != 1 {
			t.Fatalf("expected exactly 1 fire, got %d", got)
		}
		h.mu.Lock()
		pending := h.counts["p"]
		h.mu.Unlock()
		if pending != 0 {
			t.Errorf("one-shot should be removed after firing, %d still pending", pending)
		}
	})
}

func TestTimerHubRepeatsUntilCleared(t *testing.T) {
	timerTest(t, func(t *testing.T, h *TimerHub, after func(time.Duration) int64) {
		h.Schedule("p", 1, 200, true)
		if got := after(time.Second); got != 5 {
			t.Fatalf("an interval of 200 ms fired %d times in a second, want 5", got)
		}
		h.Clear("p", 1)
		if got := after(time.Hour); got != 5 {
			t.Errorf("interval kept firing after Clear: 5 -> %d", got)
		}
	})
}

func TestTimerHubClearBeforeFire(t *testing.T) {
	timerTest(t, func(t *testing.T, h *TimerHub, after func(time.Duration) int64) {
		h.Schedule("p", 1, 100, false)
		h.Clear("p", 1)
		if after(time.Hour) != 0 {
			t.Error("a cleared timer must not fire")
		}
	})
}

func TestTimerHubClampsDelayToMinimum(t *testing.T) {
	timerTest(t, func(t *testing.T, h *TimerHub, after func(time.Duration) int64) {
		// A 0ms request must be clamped up, not fire now.
		h.Schedule("p", 1, 0, false)
		if after(DefaultMinTimerDelay-time.Millisecond) != 0 {
			t.Error("0ms delay should be clamped up to the minimum, not fire immediately")
		}
		if after(time.Millisecond) != 1 {
			t.Error("timer should fire once after the clamped minimum delay")
		}
	})
}

func TestTimerHubPerPluginCap(t *testing.T) {
	h := NewTimerHub(func(string) *Loaded { return nil })
	h.maxPerPlugin = 2
	// Long delays so nothing fires during the test.
	if !h.Schedule("p", 1, 100000, false) || !h.Schedule("p", 2, 100000, false) {
		t.Fatal("first two timers should fit under the cap")
	}
	if h.Schedule("p", 3, 100000, false) {
		t.Error("third timer should be rejected by the per-plugin cap")
	}
	// Re-using an existing id replaces it and doesn't count against the cap.
	if !h.Schedule("p", 1, 100000, false) {
		t.Error("re-setting an existing id should succeed")
	}
	// A different plugin is unaffected by p's cap.
	if !h.Schedule("q", 1, 100000, false) {
		t.Error("another plugin should not be limited by p's cap")
	}
	h.CancelForPlugin("p")
	h.CancelForPlugin("q")
}

func TestTimerHubCancelForPlugin(t *testing.T) {
	h, _ := fireCounter()
	h.Schedule("p", 1, 100000, true)
	h.Schedule("p", 2, 100000, true)
	h.CancelForPlugin("p")
	h.mu.Lock()
	remaining := len(h.timers["p"])
	count := h.counts["p"]
	h.mu.Unlock()
	if remaining != 0 || count != 0 {
		t.Errorf("CancelForPlugin should drop all timers, got %d entries / count %d", remaining, count)
	}
}
