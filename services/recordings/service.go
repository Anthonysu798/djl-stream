// Package recordings keeps streams as video files on the server's own disk.
//
// It writes the packets of the broadcaster as they arrive, without a process of
// its own and without encoding anything. The packets go through a queue, so that
// nothing that happens to a recording can hold up the stream: when the disk is
// slow, a piece of the recording is missing, and when it is full, the recording
// stops.
package recordings

import (
	"context"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nareix/joy5/av"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

const (
	// problemAftermath is how long a problem is reported after it last
	// happened, so that it is still there once the show is over.
	problemAftermath = 10 * time.Minute

	// mostShows is how many recordings can be in memory. There is more than one
	// only while the disk doesn't answer.
	mostShows = 3
)

// Settings is the slice of the configuration that recordings need.
type Settings interface {
	GetRecordingsEnabled() bool
	// GetRecordingsLimit returns how many bytes all recordings may take
	// together, or 0.
	GetRecordingsLimit() int64
	GetStreamTitle() string
}

// Service records streams, and lists and deletes the recordings. Construct it
// with New.
type Service struct {
	config    Settings
	directory string
	disk      func() (Disk, error)
	now       func() time.Time
	// retryAfter is how long a recording that failed waits for its next try.
	retryAfter time.Duration

	// running counts the shows and the repair that still write.
	running sync.WaitGroup

	// mu is never held while the disk is used, because the broadcaster waits
	// for it.
	mu sync.Mutex

	stopped bool
	onAir   bool
	// starting is true until it is known which files have to be repaired.
	starting bool
	// connection is the current one of the broadcaster. Others are ignored.
	connection *connection
	// show is the recording of the current stream, or nil.
	show  *show
	shows int
	// busy has the files that are being written.
	busy map[string]Recording

	diskFull             bool
	lastFailure, lastGap time.Time

	knownMu sync.Mutex
	known   map[string]knownFile
}

// connection remembers how the broadcasting software described its video, for a
// recording that starts in the middle of a stream.
type connection struct {
	hasAudio     bool
	video, audio *av.Packet

	// queue takes the packets. It is nil while nothing is recorded, and then a
	// packet costs nothing.
	queue atomic.Pointer[queue]
}

// Deps lists what the service needs.
type Deps struct {
	Settings Settings
	// Directory is where the files go. It is created when it is needed.
	Directory string
}

// New constructs the service. Start has to be called before the first stream.
func New(deps Deps) *Service {
	s := &Service{
		config:     deps.Settings,
		directory:  deps.Directory,
		now:        time.Now,
		retryAfter: retryFailure,
		busy:       map[string]Recording{},
		known:      map[string]knownFile{},
	}
	s.disk = s.readDisk
	return s
}

func (s *Service) readDisk() (Disk, error) {
	space, err := diskOf(s.directory)
	if os.IsNotExist(err) {
		// Nothing was recorded yet.
		return diskOf(filepath.Dir(s.directory))
	}
	return space, err
}

// Start repairs recordings that were cut off when the server last stopped. It
// doesn't wait for that, nor for the disk.
func (s *Service) Start() {
	s.setStarting(true)
	s.running.Go(func() {
		defer s.setStarting(false)
		// A file that can't be repaired must not stop the server.
		defer func() {
			if reason := recover(); reason != nil {
				log.Errorf("Unable to repair the recordings: %v\n%s", reason, debug.Stack())
			}
		}()
		s.repairAll()
	})
}

func (s *Service) repairAll() {
	recordings, err := s.List()
	if err != nil {
		log.Errorln("unable to read the recordings:", err)
		return
	}
	s.repair(recordings)
}

func (s *Service) setStarting(starting bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.starting = starting
}

func (s *Service) isStarting() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.starting
}

// Stop ends the recording and waits until it is written, or until ctx ends. What
// isn't finished then is repaired at the next start.
func (s *Service) Stop(ctx context.Context) {
	s.mu.Lock()
	s.stopped = true
	s.endShow()
	s.mu.Unlock()

	finished := make(chan struct{})
	go func() {
		s.running.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-ctx.Done():
		log.Warnln("The recording could not be finished in time. The next start of the server does that.")
	}
}

// Connect is called when a broadcaster was connected, for a new stream or for one
// that goes on after its connection was lost. The function it returns takes the
// packets of that connection, and never waits for anything.
func (s *Service) Connect(continues, hasAudio bool) func(av.Packet) {
	enabled := s.config.GetRecordingsEnabled()

	s.mu.Lock()
	defer s.mu.Unlock()
	if !continues {
		s.endShow()
	}
	s.leaveConnection()
	current := &connection{hasAudio: hasAudio}
	s.connection = current
	s.onAir = true
	if s.show != nil {
		s.show.queue.connect(current, hasAudio)
		current.queue.Store(s.show.queue)
	} else if enabled {
		s.startShow()
	}
	return func(packet av.Packet) {
		if packet.Type == av.H264DecoderConfig || packet.Type == av.AACDecoderConfig {
			s.describeConnection(current, packet)
		}
		if queue := current.queue.Load(); queue != nil {
			queue.push(current, packet, s.now())
		}
	}
}

// describeConnection keeps a description of the video, of which there are only a
// few.
func (s *Service) describeConnection(current *connection, packet av.Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if packet.Type == av.H264DecoderConfig {
		current.video = &packet
	} else {
		current.audio = &packet
	}
}

// leaveConnection ignores what still arrives on the current connection. It needs
// mu.
func (s *Service) leaveConnection() {
	if s.connection != nil {
		s.connection.queue.Store(nil)
		s.connection = nil
	}
}

// End is called when the stream has ended.
func (s *Service) End() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onAir = false
	s.leaveConnection()
	s.diskFull = false
	s.endShow()
}

// SettingsChanged starts or ends the recording of the current stream after the
// streamer turned recordings on or off.
func (s *Service) SettingsChanged() {
	enabled := s.config.GetRecordingsEnabled()

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case !enabled:
		s.diskFull = false
		s.endShow()
	case s.onAir && s.show == nil:
		s.startShow()
	}
}

// startShow needs mu, like endShow.
func (s *Service) startShow() {
	if s.stopped {
		return
	}
	if s.shows >= mostShows {
		log.Errorln("Unable to record the stream. The disk still hasn't written the recordings before it.")
		s.lastFailure = time.Now()
		return
	}
	show := &show{service: s, queue: newQueue(), started: s.now()}
	s.show = show
	s.shows++

	// Whoever turns recordings on during a stream gets what comes from now on.
	if from := s.connection; from != nil {
		show.queue.connect(from, from.audio != nil || (from.hasAudio && from.video == nil))
		for _, description := range []*av.Packet{from.audio, from.video} {
			if description != nil {
				show.queue.push(from, *description, show.started)
			}
		}
		from.queue.Store(show.queue)
	}
	s.running.Go(show.run)
}

func (s *Service) endShow() {
	if s.show == nil {
		return
	}
	if s.connection != nil {
		s.connection.queue.Store(nil)
	}
	s.show.queue.close()
	s.show = nil
}

func (s *Service) showEnded() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shows--
}

// setBusy marks a file as being written. It returns false when it is already.
func (s *Service) setBusy(recording Recording) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, busy := s.busy[recording.ID]; busy {
		return false
	}
	s.busy[recording.ID] = recording
	return true
}

func (s *Service) busyRecording(id string) (Recording, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recording, ok := s.busy[id]
	return recording, ok
}

func (s *Service) partStarted(id string, info mp4.Info) {
	s.setDiskFull(false)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy[id] = Recording{ID: id, Title: info.Title, Started: info.Created, State: StateRecording, order: info.Order}
}

func (s *Service) partGrew(p *part) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recording := s.busy[p.name]
	recording.Size = p.writer.Size()
	recording.Duration = p.recordedLength()
	s.busy[p.name] = recording
}

func (s *Service) partEnded(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.busy, id)
}

func (s *Service) isDiskFull() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.diskFull
}

func (s *Service) setDiskFull(full bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// A show that is still ending says nothing about the next one.
	s.diskFull = full && s.onAir
}

func (s *Service) reportFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastFailure = time.Now()
}

func (s *Service) reportGap() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastGap = time.Now()
}

// GetWarnings returns what keeps the stream, or the next one, from being
// recorded.
func (s *Service) GetWarnings() []models.ServerWarning {
	var warnings []models.ServerWarning
	enabled := s.config.GetRecordingsEnabled()

	s.mu.Lock()
	onAir, diskFull := s.onAir, s.diskFull
	failed := time.Since(s.lastFailure) < problemAftermath
	hasGap := time.Since(s.lastGap) < problemAftermath || (s.show != nil && s.show.queue.isBehind())
	s.mu.Unlock()

	if enabled {
		if space, err := s.disk(); err == nil && (diskFull || (!onAir && space.isFull())) {
			warnings = append(warnings, models.ServerWarning{Code: models.WarningRecordingDiskFull, FreeBytes: space.FreeBytes})
		}
	}
	if failed {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningRecordingFailed})
	}
	if hasGap {
		warnings = append(warnings, models.ServerWarning{Code: models.WarningRecordingGap})
	}
	return warnings
}
