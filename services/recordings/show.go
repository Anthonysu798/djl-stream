package recordings

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"time"

	"github.com/nareix/joy5/av"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

const (
	// checkInterval is how often a recording looks at the space on the disk.
	checkInterval = 5 * time.Second

	// The time until a recording that had to stop is tried again.
	retryFullDisk = 10 * time.Second
	retryFailure  = 30 * time.Second

	// settling is how long the recording waits after the clock of the
	// broadcasting software was set anew, so that both tracks have noticed.
	settling = time.Second
	// A recording gets this many new parts for that reason, within this time.
	// Then it stops until there was none for as long, because a source that goes
	// on like this would make files without end.
	mostBreaks  = 10
	breaksCount = time.Hour

	// mostWaiting is how many packets can arrive before the format of the sound
	// is known.
	mostWaiting = 5000
)

// errDiskFull stops a recording before the disk is full.
var errDiskFull = errors.New("the disk is almost full")

// show records one stream, from its start to its end. It is one file, unless the
// format of the video changes or the recording has to stop for a while: then
// there are several, with a number.
type show struct {
	service *Service
	queue   *queue

	// started is when the show began, and name the name of its first file,
	// without its ending. It is empty until there is one.
	started time.Time
	name    string
	parts   int

	// current is the file that is being written, or nil.
	current *part

	// format is what comes in at the moment. With expectsAudio, packets wait
	// until the description of the sound has arrived.
	format       format
	expectsAudio bool
	waiting      []item

	lastCheck time.Time
	retryAt   time.Time

	// breaks is when the clock of the broadcasting software was set anew.
	breaks []time.Time

	// unfinished has the files that could not be finished, for want of space
	// usually. They are tried again when the stream has ended.
	unfinished []string
}

// run writes what is in the queue until it is closed. It runs on its own, so
// that nothing here can hold up the stream.
func (r *show) run() {
	defer r.service.showEnded()

	check := time.NewTicker(checkInterval)
	defer check.Stop()
	isIdle := false
	for {
		isCheck := false
		select {
		case <-r.queue.ready:
		case <-check.C:
			isCheck = true
		}
		// A wake-up can be left over from items that were taken already. Only
		// a whole interval without any means that nothing comes in.
		items, last := r.queue.take()
		for i := range items {
			r.guard(func() { r.handle(&items[i]) })
		}
		r.queue.done(items)
		if last {
			r.guard(r.finishPart)
			r.guard(func() { r.service.repairAgain(r.unfinished) })
			return
		}
		if len(items) > 0 {
			isIdle = false
		} else if isCheck {
			if isIdle {
				r.guard(r.idle)
			}
			isIdle = true
		}
		r.guard(r.checkDisk)
	}
}

// guard runs a step of the recording. A mistake in it costs the file, but neither
// the server nor the rest of the show.
func (r *show) guard(step func()) {
	defer func() {
		if reason := recover(); reason != nil {
			log.Errorf("The recording failed. The stream goes on, and recording is tried again in %s: %v\n%s", r.service.retryAfter, reason, debug.Stack())
			r.service.reportFailure()
			r.retryAt = time.Now().Add(r.service.retryAfter)
			r.abandon()
		}
	}()
	step()
}

func (r *show) handle(it *item) {
	if it.connected {
		r.format = format{}
		r.expectsAudio = it.hasAudio
		r.waiting = nil
		r.interrupt()
		return
	}
	if it.gap {
		log.Warnln("The disk is too slow to record all of the stream. A piece of the recording is missing.")
		r.service.reportGap()
		r.interrupt()
	}
	if !r.expectsAudio {
		r.packet(it.packet, it.arrived)
		return
	}

	if it.packet.Type == av.AACDecoderConfig {
		r.packet(it.packet, it.arrived)
	} else if r.waiting = append(r.waiting, *it); len(r.waiting) < mostWaiting {
		return
	}
	waiting := r.waiting
	r.waiting = nil
	r.expectsAudio = false
	for i := range waiting {
		r.packet(waiting[i].packet, waiting[i].arrived)
	}
}

// idle is called while nothing comes in, such as when the connection to the
// broadcaster was lost. What is there is written, in case that is the end.
func (r *show) idle() {
	if r.current == nil {
		return
	}
	if err := r.current.flush(); err != nil {
		r.fail(err)
	}
}

func (r *show) interrupt() {
	if r.current == nil {
		return
	}
	if err := r.current.interrupt(); err != nil {
		r.fail(err)
	}
}

func (r *show) packet(packet av.Packet, arrived time.Time) {
	switch packet.Type {
	case av.H264DecoderConfig:
		r.format.video = packet.Data
		return
	case av.AACDecoderConfig:
		r.format.audio = packet.Data
		return
	case av.H264:
		if packet.IsKeyFrame {
			r.preparePart(arrived)
		}
	}

	// A file has one format. Until the next keyframe nothing goes with a new
	// one.
	if r.current == nil || !r.current.format.equal(r.format) {
		return
	}
	if packet.Type != av.H264 && packet.Type != av.AAC {
		return
	}
	switch err := r.current.add(packet, arrived); {
	case errors.Is(err, errClockBroke):
		r.clockBroke(arrived)
	case err != nil:
		r.fail(err)
	}
}

// clockBroke ends the file. The next one starts with a keyframe, and is aligned
// afresh.
func (r *show) clockBroke(arrived time.Time) {
	r.finishPart()
	r.breaks = slices.DeleteFunc(r.breaks, func(at time.Time) bool { return arrived.Sub(at) > breaksCount })
	r.breaks = append(r.breaks, arrived)
	if len(r.breaks) > mostBreaks {
		log.Errorln("The clock of the broadcasting software is set anew again and again. The stream goes on, but is not recorded until that has stopped for an hour.")
		r.service.reportFailure()
		return
	}
	log.Warnln("The clock of the broadcasting software was set anew. The recording goes on in a new file.")
}

// isSettling reports whether the clock was only just set anew.
func (r *show) isSettling(arrived time.Time) bool {
	return len(r.breaks) > 0 && arrived.Sub(r.breaks[len(r.breaks)-1]) < settling
}

// isPaused reports whether the clock was set anew too often.
func (r *show) isPaused(arrived time.Time) bool {
	return len(r.breaks) > mostBreaks && arrived.Sub(r.breaks[len(r.breaks)-1]) < breaksCount
}

// preparePart makes sure that there is a file for a keyframe, if there can be
// one.
func (r *show) preparePart(arrived time.Time) {
	if r.current != nil && !r.current.format.equal(r.format) {
		log.Infoln("The format of the video has changed. The recording goes on in a new file.")
		r.finishPart()
	}
	if r.current != nil && r.current.isLong() {
		log.Infoln("The recording is very long. It goes on in a new file.")
		r.finishPart()
	}
	if r.current != nil || r.format.video == nil || time.Now().Before(r.retryAt) || r.isSettling(arrived) {
		return
	}
	if r.isPaused(arrived) {
		r.service.reportFailure()
		return
	}
	if err := r.startPart(); err != nil {
		r.fail(err)
	}
}

func (r *show) startPart() error {
	service := r.service
	if err := os.MkdirAll(service.directory, 0o700); err != nil {
		return err
	}
	if err := service.keepLimit(r.name); err != nil {
		log.Errorln("unable to keep the limit for recordings:", err)
	}
	space, err := service.disk()
	if err != nil {
		return err
	}
	if space.isFull() || (service.isDiskFull() && !space.hasRoomAgain()) {
		return errDiskFull
	}

	order, err := service.nextOrder()
	if err != nil {
		return err
	}
	file, name, err := r.createFile()
	if err != nil {
		return err
	}
	// Until there is a part, nobody else ends what createFile has begun.
	defer func() {
		if r.current == nil {
			_ = file.Close()
			_ = os.Remove(file.Name())
			service.partEnded(name)
		}
	}()
	info := mp4.Info{Title: service.config.GetStreamTitle(), Created: service.now(), Order: order}
	part, err := newPart(name, file, r.format, info)
	if err != nil {
		return err
	}
	r.current = part
	r.lastCheck = time.Now()
	service.partStarted(name, info)
	log.Infof("Recording the stream to %s.", file.Name())
	return nil
}

// createFile creates the file for the next part, which counts as busy from then
// on. The name is only the date, so that it is safe everywhere and says nothing
// that it shouldn't.
func (r *show) createFile() (*os.File, string, error) {
	if r.name == "" {
		name, err := r.service.freeName(r.started)
		if err != nil {
			return nil, "", err
		}
		r.name = name
	}
	for {
		r.parts++
		name := r.name
		if r.parts > 1 {
			name = fmt.Sprintf("%s_part%d", r.name, r.parts)
		}
		if !r.service.setBusy(Recording{ID: name, Started: r.started, State: StateRecording}) {
			continue
		}
		file, err := os.OpenFile(r.service.path(name), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: made of a date and a number
		if err == nil {
			return file, name, nil
		}
		r.service.partEnded(name)
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
}

// fail stops the recording for a while. The stream goes on.
func (r *show) fail(err error) {
	r.finishPart()
	// Something else can fill the disk between two checks.
	if space, diskErr := r.service.disk(); diskErr == nil && space.isFull() {
		log.Debugln("Recording stopped because of a full disk:", err)
		err = errDiskFull
	}
	if errors.Is(err, errDiskFull) {
		if !r.service.isDiskFull() {
			log.Warnln("Recording has stopped because the disk is almost full. The stream goes on. Delete recordings or other files to record again.")
		}
		r.service.setDiskFull(true)
		r.retryAt = time.Now().Add(retryFullDisk)
		return
	}
	log.Errorf("Unable to record the stream. The stream goes on, and recording is tried again in %s: %v", r.service.retryAfter, err)
	r.service.reportFailure()
	r.retryAt = time.Now().Add(r.service.retryAfter)
}

func (r *show) finishPart() {
	if r.current == nil {
		return
	}
	part := r.current
	r.current = nil
	err := part.finish(r.service.config.GetStreamTitle())
	r.service.partEnded(part.name)
	switch {
	case errors.Is(err, errEmpty):
		log.Debugln("The recording was too short to keep it:", err)
		r.parts--
	case err != nil:
		log.Warnf("The recording %s could not be finished. It can be played, and is tried again later: %v", part.name, err)
		r.unfinished = append(r.unfinished, part.name)
	default:
		log.Infof("The recording %s is finished: %s, %d MB.", part.name, part.recordedLength().Round(time.Second), part.writer.Size()>>20)
	}
}

// abandon lets go of a file that can't be finished anymore.
func (r *show) abandon() {
	if r.current == nil {
		return
	}
	_ = r.current.file.Close()
	r.service.partEnded(r.current.name)
	r.unfinished = append(r.unfinished, r.current.name)
	r.current = nil
}

// checkDisk stops the recording well before the disk is full.
func (r *show) checkDisk() {
	if r.current == nil {
		return
	}
	r.service.partGrew(r.current)
	if time.Since(r.lastCheck) < checkInterval {
		return
	}
	r.lastCheck = time.Now()

	space, err := r.service.disk()
	if err != nil {
		log.Debugln("unable to read the space on the disk:", err)
		return
	}
	if space.isFull() {
		r.fail(errDiskFull)
	}
}
