package utils

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRecentCache(t *testing.T) {
	now := time.Unix(0, 0)
	cache := NewRecentCache[string, int](2, time.Second, func() time.Time { return now })
	looks := 0
	look := func() (int, error) {
		looks++
		return looks, nil
	}
	expect := func(what, key string, want int) {
		t.Helper()
		if got, err := cache.Get(key, look); got != want || err != nil {
			t.Errorf("%s: %d, %v, want %d", what, got, err, want)
		}
	}
	expect("the first time", "a", 1)
	expect("again", "a", 1)
	now = now.Add(time.Second)
	expect("later", "a", 2)
	expect("something else", "b", 3)
	expect("used lately", "a", 2)
	expect("one too many", "c", 4)
	expect("still there", "a", 2)
	expect("pushed out", "b", 5)
	cache.Forget("b")
	expect("forgotten", "b", 6)
	cache.Clear()
	expect("cleared", "b", 7)
	if len(cache.entries) != 1 || cache.order.Len() != 1 {
		t.Errorf("%d entries, %d in order", len(cache.entries), cache.order.Len())
	}
}

func TestRecentCacheDoesNotKeepErrors(t *testing.T) {
	cache := NewRecentCache[string, int](2, time.Hour, time.Now)
	wrong := errors.New("wrong")
	if _, err := cache.Get("a", func() (int, error) { return 0, wrong }); !errors.Is(err, wrong) {
		t.Errorf("err = %v", err)
	}
	func() {
		defer func() { _ = recover() }()
		_, _ = cache.Get("a", func() (int, error) { panic("broken") })
	}()
	if value, err := cache.Get("a", func() (int, error) { return 3, nil }); value != 3 || err != nil {
		t.Errorf("value = %d, %v", value, err)
	}
}

func TestRecentCacheAsksOnceAtTheSameMoment(t *testing.T) {
	cache := NewRecentCache[string, int](2, time.Hour, time.Now)
	var looks atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			value, err := cache.Get("a", func() (int, error) {
				looks.Add(1)
				time.Sleep(20 * time.Millisecond)
				return 7, nil
			})
			if value != 7 || err != nil {
				t.Errorf("value = %d, %v", value, err)
			}
		})
	}
	wg.Wait()
	if looks.Load() != 1 {
		t.Errorf("looked %d times", looks.Load())
	}
}

func TestRecentCacheDropsAnAnswerFromBeforeAChange(t *testing.T) {
	cache := NewRecentCache[string, string](2, time.Hour, time.Now)
	started, changed, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		_, _ = cache.Get("a", func() (string, error) {
			close(started)
			<-changed
			return "old", nil
		})
	}()
	<-started
	cache.Forget("a")
	close(changed)
	<-done
	if value, _ := cache.Get("a", func() (string, error) { return "new", nil }); value != "new" {
		t.Errorf("value = %s", value)
	}
}
