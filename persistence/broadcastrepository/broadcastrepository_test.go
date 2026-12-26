package broadcastrepository

import (
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

func newTestRepository(t *testing.T) *Repository {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	return New(ds)
}

func (r *Repository) mustStart(t *testing.T, id, channelID string, startedAt time.Time) {
	t.Helper()
	if err := r.Start(models.Broadcast{ID: id, ChannelID: channelID, Title: "Title of " + id, Category: &models.Category{ID: "music"}, StartedAt: startedAt}); err != nil {
		t.Fatal(err)
	}
}

func TestBroadcastsOfAChannel(t *testing.T) {
	r := newTestRepository(t)
	// In a time zone other than UTC, which must not change what comes after what.
	start := time.Date(2026, 7, 1, 23, 30, 0, 0, time.FixedZone("", -5*60*60))
	r.mustStart(t, "first", "ada", start)
	r.mustStart(t, "second", "ada", start.Add(time.Hour))
	r.mustStart(t, "running", "ada", start.Add(2*time.Hour))
	r.mustStart(t, "other", "ben", start)

	for _, viewers := range []int{1, 4, 3} {
		if err := r.AddSample("second", start, viewers, viewers+1); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Describe("second", "New title", nil); err != nil {
		t.Fatal(err)
	}
	for id, channelID := range map[string]string{"first": "ada", "second": "ada", "other": "ben"} {
		if err := r.End(id, channelID, start.Add(90*time.Minute), 2); err != nil {
			t.Fatal(err)
		}
	}

	ended, err := r.Ended("ada", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(ended) != 2 || ended[0].ID != "second" || ended[1].ID != "first" {
		t.Fatalf("ended: %+v", ended)
	}
	second, first := ended[0], ended[1]
	if second.Title != "New title" || second.Category != nil || second.PeakViewers != 5 || second.AverageViewers != 3 {
		t.Errorf("second: %+v", second)
	}
	if first.Category == nil || first.Category.Slug != "music" || first.Category.Name != "Music" || first.PeakViewers != 2 || first.AverageViewers != 0 {
		t.Errorf("first: %+v", first)
	}
	if !first.StartedAt.Equal(start) || !first.EndedAt.Equal(start.Add(90*time.Minute)) {
		t.Errorf("first was from %s to %s", first.StartedAt, first.EndedAt)
	}
	if one, err := r.Ended("ada", 1); err != nil || len(one) != 1 {
		t.Errorf("%+v, %v", one, err)
	}

	since, err := r.Since("ada", start.Add(time.Hour))
	if err != nil || len(since) != 2 || since[0].ID != "running" || since[0].EndedAt != nil || since[1].ID != "second" {
		t.Errorf("since: %+v, %v", since, err)
	}
	if none, err := r.Since("nobody", start); err != nil || len(none) != 0 {
		t.Errorf("%+v, %v", none, err)
	}
}

func TestBroadcastsThatWereLeftOpen(t *testing.T) {
	r := newTestRepository(t)
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	r.mustStart(t, "open", "ada", start)
	r.mustStart(t, "short", "ben", start)
	last := start.Add(215 * time.Second)
	for _, at := range []time.Time{start.Add(time.Second), last} {
		if err := r.AddSample("open", at, 0, 0); err != nil {
			t.Fatal(err)
		}
	}
	if ended, err := r.EndAll(); err != nil || ended != 2 {
		t.Fatalf("%d, %v", ended, err)
	}
	if ended, err := r.EndAll(); err != nil || ended != 0 {
		t.Errorf("%d, %v", ended, err)
	}
	if ended, err := r.Ended("ada", 1); err != nil || len(ended) != 1 || !ended[0].EndedAt.Equal(last) {
		t.Errorf("%+v, %v", ended, err)
	}
	if ended, err := r.Ended("ben", 1); err != nil || len(ended) != 1 || !ended[0].EndedAt.Equal(start) {
		t.Errorf("without a sample: %+v, %v", ended, err)
	}
}
