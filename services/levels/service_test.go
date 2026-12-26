package levels

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/levelrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

type testLevels struct {
	*Service
	ds    *datastore.Datastore
	clock time.Time
}

func newTestLevels(t *testing.T, accounts ...string) *testLevels {
	t.Helper()
	dir := t.TempDir()
	ds, err := datastore.SetupPersistence(filepath.Join(dir, "test.db"), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ds.DB.Close() })
	s := &testLevels{
		Service: New(Deps{Repository: levelrepository.New(ds)}),
		ds:      ds,
		clock:   time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
	}
	s.now = func() time.Time { return s.clock }
	for _, id := range accounts {
		if _, err := ds.DB.Exec(`INSERT INTO account_levels (account_id) VALUES (?)`, id); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func (s *testLevels) xp(t *testing.T, accountID string) int {
	t.Helper()
	summary, err := s.Summary(accountID)
	if err != nil {
		t.Fatal(err)
	}
	if level := s.Level(accountID); level != summary.Level {
		t.Errorf("Level = %d, but the summary says %d", level, summary.Level)
	}
	return summary.XP
}

func (s *testLevels) expectXP(t *testing.T, accountID string, want int) {
	t.Helper()
	if got := s.xp(t, accountID); got != want {
		t.Errorf("XP = %d, want %d", got, want)
	}
}

// pass repeats a report for some time.
func (s *testLevels) pass(duration, every time.Duration, report func()) {
	for end := s.clock.Add(duration); s.clock.Before(end); {
		s.clock = s.clock.Add(every)
		report()
	}
}

func TestCurve(t *testing.T) {
	for xp, want := range map[int]int{0: 1, 99: 1, 100: 2, 299: 2, 300: 3, 599: 3, 600: 4, 494999: 99, 495000: 100, 10000000: 100} {
		if got := ForXP(xp); got != want {
			t.Errorf("ForXP(%d) = %d, want %d", xp, got, want)
		}
	}
	now := time.Now()
	middle := summarize(levelrepository.Level{XP: 150}, now)
	if middle.LevelStartXP != 100 || middle.NextLevelXP != 300 {
		t.Errorf("level 2 goes from %d to %d", middle.LevelStartXP, middle.NextLevelXP)
	}
	top := summarize(levelrepository.Level{XP: 600000}, now)
	if top.Level != 100 || top.LevelStartXP != 495000 || top.NextLevelXP != 495000 {
		t.Errorf("the highest level is %+v", top)
	}
}

func TestWatchingCountsTimeOnce(t *testing.T) {
	s := newTestLevels(t, "one", "tabs")
	report := func() {
		s.Watched("one")
		// Three tabs, at slightly different moments.
		s.Watched("tabs")
		s.clock = s.clock.Add(time.Second)
		s.Watched("tabs")
		s.clock = s.clock.Add(time.Second)
		s.Watched("tabs")
	}
	report()
	s.pass(5*time.Minute-40*time.Second, 28*time.Second, report)
	s.expectXP(t, "one", 0)
	s.expectXP(t, "tabs", 0)
	s.pass(time.Minute, 28*time.Second, report)
	s.expectXP(t, "one", 10)
	s.expectXP(t, "tabs", 10)
	s.pass(5*time.Minute, 28*time.Second, report)
	s.expectXP(t, "one", 20)
	s.expectXP(t, "tabs", 20)
}

func TestWatchingLeavesOutBreaks(t *testing.T) {
	s := newTestLevels(t, "a")
	watch := func() { s.Watched("a") }
	watch()
	s.pass(4*time.Minute, 30*time.Second, watch)
	s.clock = s.clock.Add(20 * time.Minute)
	watch()
	s.expectXP(t, "a", 0)
	s.pass(time.Minute, 30*time.Second, watch)
	s.expectXP(t, "a", 10)
}

func TestWatchingHasADailyLimit(t *testing.T) {
	s := newTestLevels(t, "a")
	s.clock = time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	watch := func() { s.Watched("a") }
	s.pass(10*time.Hour, 30*time.Second, watch)
	s.expectXP(t, "a", 240)
	s.clock = time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)
	watch()
	s.pass(5*time.Minute, 30*time.Second, watch)
	s.expectXP(t, "a", 250)
}

func TestChatting(t *testing.T) {
	s := newTestLevels(t, "a")
	for range 10 {
		s.Chatted("a")
		s.clock = s.clock.Add(5 * time.Second)
	}
	s.expectXP(t, "a", 5)
	s.clock = s.clock.Add(10 * time.Second)
	s.Chatted("a")
	s.expectXP(t, "a", 10)
	s.pass(time.Hour, time.Minute, func() { s.Chatted("a") })
	s.expectXP(t, "a", 100)
}

func TestStreaming(t *testing.T) {
	s := newTestLevels(t, "a")
	s.Streamed("a")
	s.pass(9*time.Minute, time.Minute, func() { s.Streamed("a") })
	s.expectXP(t, "a", 0)
	s.pass(time.Minute, time.Minute, func() { s.Streamed("a") })
	s.expectXP(t, "a", 20)
	s.pass(5*time.Hour, time.Minute, func() { s.Streamed("a") })
	s.expectXP(t, "a", 240)
}

func TestFollowingPaysOncePerChannel(t *testing.T) {
	s := newTestLevels(t, "a")
	s.Followed("a", "x")
	s.Followed("a", "x")
	s.expectXP(t, "a", 10)
	for i := range 7 {
		s.Followed("a", fmt.Sprint("channel", i))
	}
	s.expectXP(t, "a", 50)

	// Neither the first one nor those above the limit pay on another day.
	s.clock = s.clock.AddDate(0, 0, 1)
	s.Followed("a", "x")
	s.Followed("a", "channel6")
	s.expectXP(t, "a", 50)
	s.Followed("a", "new")
	s.expectXP(t, "a", 60)
}

func TestDailyStreak(t *testing.T) {
	s := newTestLevels(t, "a")
	total := 0
	for i, reward := range []int{60, 70, 80, 90, 100, 110, 120, 120} {
		before, err := s.Details("a")
		if err != nil {
			t.Fatal(err)
		}
		if !before.Summary.CanClaim || before.Summary.NextReward != reward || before.Summary.StreakDays != i {
			t.Fatalf("day %d starts with %+v, want a reward of %d", i+1, before.Summary, reward)
		}
		after, err := s.ClaimDaily("a")
		if err != nil {
			t.Fatal(err)
		}
		total += reward
		if after.Summary.XP != total || after.Summary.StreakDays != i+1 || after.Summary.CanClaim || after.LongestStreak != i+1 {
			t.Fatalf("day %d ends with %+v, want %d XP", i+1, after.Summary, total)
		}
		if days := min(i+1, 7); len(after.ClaimedDays) != days {
			t.Errorf("day %d shows the claims of %v", i+1, after.ClaimedDays)
		}
		if _, err := s.ClaimDaily("a"); !errors.Is(err, ErrAlreadyClaimed) {
			t.Fatalf("a second claim: %v", err)
		}
		s.clock = s.clock.AddDate(0, 0, 1)
	}

	// The day after the last one is missed.
	s.clock = s.clock.AddDate(0, 0, 1)
	missed, err := s.Details("a")
	if err != nil {
		t.Fatal(err)
	}
	if missed.Summary.StreakDays != 0 || missed.Summary.NextReward != 60 || missed.LongestStreak != 8 {
		t.Errorf("after a missed day: %+v", missed)
	}
	again, err := s.ClaimDaily("a")
	if err != nil || again.Summary.StreakDays != 1 || again.Summary.XP != total+60 || again.LongestStreak != 8 {
		t.Errorf("claiming again: %+v, %v", again, err)
	}
}

func TestDetailsOfToday(t *testing.T) {
	s := newTestLevels(t, "a")
	s.Chatted("a")
	s.Followed("a", "x")
	if _, err := s.ClaimDaily("a"); err != nil {
		t.Fatal(err)
	}
	details, err := s.Details("a")
	if err != nil {
		t.Fatal(err)
	}
	want := []Earned{{"watch", 0, 240}, {"chat", 5, 100}, {"follow", 10, 50}, {"stream", 0, 240}, {"daily", 60, 60}}
	if fmt.Sprint(details.Today) != fmt.Sprint(want) {
		t.Errorf("today = %v, want %v", details.Today, want)
	}

	// Old days are forgotten, but not which follows have paid.
	s.clock = s.clock.AddDate(0, 0, 30)
	if _, err := s.ClaimDaily("a"); err != nil {
		t.Fatal(err)
	}
	s.Followed("a", "x")
	s.expectXP(t, "a", 5+10+60+60)
	var rows int
	if err := s.ds.DB.QueryRow(`SELECT COUNT(*) FROM account_xp_days WHERE account_id = 'a'`).Scan(&rows); err != nil || rows != 2 {
		t.Errorf("%d rows are left, %v", rows, err)
	}
}

func TestClaimsAtTheSameMomentPayOnce(t *testing.T) {
	s := newTestLevels(t, "a")
	var claimed atomic.Int32
	atOnce(20, func(int) {
		if _, err := s.ClaimDaily("a"); err == nil {
			claimed.Add(1)
		} else if !errors.Is(err, ErrAlreadyClaimed) {
			t.Error(err)
		}
	})
	if claimed.Load() != 1 {
		t.Errorf("%d claims worked", claimed.Load())
	}
	s.expectXP(t, "a", 60)
}

func TestReportsAtTheSameMoment(t *testing.T) {
	s := newTestLevels(t, "a")
	atOnce(20, func(i int) {
		s.Chatted("a")
		s.Followed("a", fmt.Sprint(i%3))
		s.Watched("a")
		s.Level("a")
	})
	s.expectXP(t, "a", 5+30)
}

func TestDeletedAccountEarnsNothing(t *testing.T) {
	s := newTestLevels(t)
	s.Followed("gone", "x")
	s.Chatted("gone")
	if _, err := s.ClaimDaily("gone"); !errors.Is(err, models.ErrAccountNotFound) {
		t.Errorf("claiming: %v", err)
	}
	if level := s.Level("gone"); level != 1 {
		t.Errorf("level = %d", level)
	}
	var rows int
	if err := s.ds.DB.QueryRow(`SELECT COUNT(*) FROM account_xp_days`).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("%d rows were left behind, %v", rows, err)
	}
}

func TestLevelFollowsChanges(t *testing.T) {
	s := newTestLevels(t, "a")
	if level := s.Level("a"); level != 1 {
		t.Fatalf("level = %d", level)
	}
	for range 2 {
		if _, err := s.ClaimDaily("a"); err != nil {
			t.Fatal(err)
		}
		s.clock = s.clock.AddDate(0, 0, 1)
	}
	if level := s.Level("a"); level != 2 {
		t.Errorf("level = %d after 130 XP", level)
	}
}

func TestCacheIsBounded(t *testing.T) {
	cache := newExperienceCache()
	for i := range maxCachedLevels + 100 {
		cache.raise(fmt.Sprint(i), i)
	}
	if len(cache.accounts) != maxCachedLevels {
		t.Errorf("%d levels are cached", len(cache.accounts))
	}
	last := fmt.Sprint(maxCachedLevels + 99)
	cache.raise(last, 1)
	if xp, known := cache.get(last); !known || xp != maxCachedLevels+99 {
		t.Errorf("a late answer replaced a newer one: %d", xp)
	}
}

func TestStopwatchForgetsPeopleWhoLeft(t *testing.T) {
	watch := newStopwatch(watchPeriod, watchGap)
	now := time.Now()
	for i := range 100 {
		watch.full(fmt.Sprint(i), now)
	}
	watch.full("here", now.Add(2*time.Hour))
	if len(watch.people) != 1 {
		t.Errorf("%d people are remembered", len(watch.people))
	}
}

func atOnce(times int, run func(i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range times {
		wg.Go(func() {
			<-start
			run(i)
		})
	}
	close(start)
	wg.Wait()
}
