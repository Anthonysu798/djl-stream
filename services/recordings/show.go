package recordings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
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

	// name is the name of the first file, without its ending.
	name  string
	parts int

	// current is the file that is being written, or nil.
	current *part

	// format is what comes in at the moment. With expectsAudio, packets wait
	// until the description of the sound has arrived.
	format       format
	expectsAudio bool
	waiting      []av.Packet

	lastCheck time.Time
	retryAt   time.Time

	// unfinished has the files that could not be finished, for want of space
	// usually. They are tried again when the stream has ended.
	unfinished []string
}

// run writes what is in the queue until it is closed. It runs on its own, so
// that nothing here can hold up the stream.
func (r *show) run() {
	defer r.service.showEnded(r)
	defer func() {
		if reason := recover(); reason != nil {
			log.Errorf("The recording failed. The stream goes on without it: %v\n%s", reason, debug.Stack())
			r.queue.close()
			r.service.reportFailure()
			r.abandon()
		}
	}()

	check := time.NewTicker(checkInterval)
	defer check.Stop()
	for {
		select {
		case <-r.queue.ready:
		case <-check.C:
		}
		items, last := r.queue.take()
		for i := range items {
			r.handle(&items[i])
		}
		r.queue.done(items)
		if last {
			r.finishPart()
			r.service.repairAgain(r.unfinished)
			return
		}
		if len(items) == 0 {
			r.idle()
		}
		r.checkDisk()
	}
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
		r.packet(it.packet)
		return
	}

	if it.packet.Type == av.AACDecoderConfig {
		r.packet(it.packet)
	} else if r.waiting = append(r.waiting, it.packet); len(r.waiting) < mostWaiting {
		return
	}
	waiting := r.waiting
	r.waiting = nil
	r.expectsAudio = false
	for _, packet := range waiting {
		r.packet(packet)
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

func (r *show) packet(packet av.Packet) {
	switch packet.Type {
	case av.H264DecoderConfig:
		r.format.video = packet.Data
		return
	case av.AACDecoderConfig:
		r.format.audio = packet.Data
		return
	case av.H264:
		if packet.IsKeyFrame {
			r.preparePart()
		}
	}

	// A file has one format. Until the next keyframe nothing goes with a new
	// one.
	if r.current == nil || !r.current.format.equal(r.format) {
		return
	}
	var err error
	switch packet.Type {
	case av.H264:
		err = r.current.addVideo(packet)
	case av.AAC:
		err = r.current.addAudio(packet)
	}
	if err != nil {
		r.fail(err)
	}
}

// preparePart makes sure that there is a file for a keyframe, if there can be
// one.
func (r *show) preparePart() {
	if r.current != nil && !r.current.format.equal(r.format) {
		log.Infoln("The format of the video has changed. The recording goes on in a new file.")
		r.finishPart()
	}
	if r.current != nil || r.format.video == nil || time.Now().Before(r.retryAt) {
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
	service.keepLimit(r)
	space, err := service.disk()
	if err != nil {
		return err
	}
	if space.isFull() || (service.isDiskFull() && !space.hasRoomAgain()) {
		return errDiskFull
	}

	file, name, err := r.createFile()
	if err != nil {
		return err
	}
	info := mp4.Info{Title: service.config.GetStreamTitle(), Created: time.Now()}
	part, err := newPart(name, file, r.format, info)
	if err != nil {
		return errors.Join(err, file.Close(), os.Remove(file.Name()))
	}
	r.parts++
	r.current = part
	r.lastCheck = time.Now()
	service.partStarted(name, info)
	log.Infof("Recording the stream to %s.", file.Name())
	return nil
}

// createFile creates the file for the next part. The name is only the date, so
// that it is safe everywhere and says nothing that it shouldn't.
func (r *show) createFile() (*os.File, string, error) {
	const mostAttempts = 100
	for attempt := range mostAttempts {
		name := r.name
		if number := r.parts + 1 + attempt; number > 1 {
			name = fmt.Sprintf("%s_part%d", r.name, number)
		}
		path := filepath.Join(r.service.directory, name+extension)
		file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: made of a date and a number
		if err == nil {
			r.parts += attempt
			return file, name, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", errors.New("there are too many recordings with the same date")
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
	log.Errorf("Unable to record the stream. The stream goes on, and recording is tried again in %s: %v", retryFailure, err)
	r.service.reportFailure()
	r.retryAt = time.Now().Add(retryFailure)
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
		log.Debugln("The recording had no video:", err)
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
	r.current = nil
}

// checkDisk stops the recording well before the disk is full, and keeps the
// limit for all recordings.
func (r *show) checkDisk() {
	if r.current == nil {
		return
	}
	r.service.partGrew(r.current)
	if time.Since(r.lastCheck) < checkInterval {
		return
	}
	r.lastCheck = time.Now()
	r.service.keepLimit(r)

	space, err := r.service.disk()
	if err != nil {
		log.Debugln("unable to read the space on the disk:", err)
		return
	}
	if space.isFull() {
		r.fail(errDiskFull)
	}
}
