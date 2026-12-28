package broadcasts

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// slowPictures takes a while for each picture, and notes how many are made at
// the same time.
type slowPictures struct {
	takes        time.Duration
	running, top *atomic.Int32
	made         atomic.Int32
	err          error
}

func (p *slowPictures) UpdateThumbnail(ctx context.Context, previous string) (string, error) {
	running := p.running.Add(1)
	defer p.running.Add(-1)
	for top := p.top.Load(); running > top && !p.top.CompareAndSwap(top, running); top = p.top.Load() {
		continue
	}
	select {
	case <-ctx.Done():
		return previous, ctx.Err()
	case <-time.After(p.takes):
	}
	if p.err != nil {
		return previous, p.err
	}
	return fmt.Sprint(p.made.Add(1)), nil
}

func TestManyChannelsShareTheWorkers(t *testing.T) {
	m := newPictureMaker()
	m.interval = time.Millisecond
	var running, top atomic.Int32
	var pictures []*slowPictures
	var stops []func()
	var news atomic.Int32
	for range 20 {
		p := &slowPictures{takes: 5 * time.Millisecond, running: &running, top: &top}
		pictures = append(pictures, p)
		stops = append(stops, m.start(p, func() { news.Add(1) }))
	}
	for _, p := range pictures {
		eventually(t, "every channel has a picture", func() bool { return p.made.Load() > 0 })
	}
	for _, stop := range stops {
		stop()
	}
	if top.Load() != pictureWorkers {
		t.Errorf("%d pictures were made at the same time, want %d", top.Load(), pictureWorkers)
	}
	if running.Load() != 0 || len(m.workers) != 0 {
		t.Error("something still runs after the end")
	}
	total := int32(0)
	for _, p := range pictures {
		total += p.made.Load()
	}
	// Nobody hears of a picture that is done in the moment that its channel stops.
	if missing := total - news.Load(); missing < 0 || missing > int32(len(pictures)) || news.Load() == 0 {
		t.Errorf("heard of %d pictures, but %d were made", news.Load(), total)
	}
}

func TestFailedPictureIsNotNews(t *testing.T) {
	m := newPictureMaker()
	m.interval = time.Millisecond
	var running, top atomic.Int32
	p := &slowPictures{running: &running, top: &top, err: errors.New("no")}
	stop := m.start(p, func() { t.Error("there is no picture") })
	time.Sleep(30 * time.Millisecond)
	stop()
}

func TestPicturesGetRarerWhenTheWorkersFallBehind(t *testing.T) {
	m := newPictureMaker()
	for took, want := range map[time.Duration]time.Duration{
		200 * time.Millisecond: pictureInterval,
		5 * time.Second:        50 * time.Second,
		time.Hour:              maxPictureInterval,
	} {
		if got := m.pauseAfter(took); got != want {
			t.Errorf("a picture that took %s is followed by the next after %s, want %s", took, got, want)
		}
	}
}
