package broadcasts

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"
)

const (
	// pictureWorkers is how many pictures are made at the same time, for all
	// channels together.
	pictureWorkers = 2

	// pictureInterval is how long a picture of a live channel is good for.
	pictureInterval = 20 * time.Second

	// maxPictureInterval is how old it can get when there are too many channels.
	maxPictureInterval = 5 * time.Minute

	// pictureLimit is how long making one may take.
	pictureLimit = 15 * time.Second
)

// pictured is a stream that pictures can be made of.
type pictured interface {
	// UpdateThumbnail makes a picture of the newest video, unless that is still
	// the one that previous names. It returns the name of what it used.
	UpdateThumbnail(ctx context.Context, previous string) (string, error)
}

// pictureMaker makes the thumbnails of the live channels. Every one of them runs
// ffmpeg, so only a few are made at a time.
type pictureMaker struct {
	workers  chan struct{}
	interval time.Duration
}

func newPictureMaker() pictureMaker {
	return pictureMaker{workers: make(chan struct{}, pictureWorkers), interval: pictureInterval}
}

// start makes a picture now and again and again after that. onNew is told about
// each. Nothing runs anymore when stop returns.
func (m pictureMaker) start(playing pictured, onNew func()) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		m.run(ctx, playing, onNew)
	}()
	return func() {
		cancel()
		<-stopped
	}
}

func (m pictureMaker) run(ctx context.Context, playing pictured, onNew func()) {
	var previous string
	hasFailed := false
	for {
		asked := time.Now()
		used, err := m.makeOne(ctx, playing, previous)
		if ctx.Err() != nil {
			return
		}
		if err != nil && !hasFailed {
			// Once is enough. It is likely to go wrong every time.
			hasFailed = true
			log.Warnln("Unable to generate the thumbnail of a channel:", err)
		}
		if err == nil && used != previous {
			previous = used
			onNew()
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(m.pauseAfter(time.Since(asked))):
		}
	}
}

// makeOne waits until it is the turn of this stream.
func (m pictureMaker) makeOne(ctx context.Context, playing pictured, previous string) (string, error) {
	select {
	case m.workers <- struct{}{}:
	case <-ctx.Done():
		return previous, ctx.Err()
	}
	defer func() { <-m.workers }()

	ctx, cancel := context.WithTimeout(ctx, pictureLimit)
	defer cancel()
	return playing.UpdateThumbnail(ctx, previous)
}

// pauseAfter returns when to make the next picture after one that took this
// long, with the time it waited for its turn. The longer that is, the less often
// everybody gets one, until the workers keep up.
func (m pictureMaker) pauseAfter(took time.Duration) time.Duration {
	return min(max(m.interval, 10*took), maxPictureInterval)
}
