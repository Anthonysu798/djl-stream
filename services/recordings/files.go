package recordings

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

const (
	extension  = ".mp4"
	nameFormat = "2006-01-02_15-04-05"
)

// namePattern matches the names that this package gives. Everything else in the
// directory is left alone, and no request can ask for it.
var namePattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2})(?:_part(\d{1,9}))?$`)

var (
	// ErrNotFound is returned for a recording that doesn't exist.
	ErrNotFound = errors.New("there is no such recording")
	// ErrBusy is returned for a recording that is still being written.
	ErrBusy = errors.New("the recording is still being written")
)

// State says whether a recording is complete.
type State string

const (
	// StateRecording is a file that is being written.
	StateRecording State = "recording"
	// StateRepairing is a file that was cut off and is being finished.
	StateRepairing State = "repairing"
	// StateReady is a complete file.
	StateReady State = "ready"
	// StateUnfinished is a file that was cut off and could not be finished.
	StateUnfinished State = "unfinished"
)

// Recording is one file.
type Recording struct {
	ID       string
	Title    string
	Started  time.Time
	Duration time.Duration
	Size     int64
	State    State
	// Part counts the files of one stream. It is 0 when there is only one.
	Part int

	// order is higher for a recording that was made later. It is 0 for a file
	// that this server didn't write.
	order uint64
}

// knownFile keeps what was read from a file for as long as it doesn't change.
type knownFile struct {
	size    int64
	changed time.Time
	details mp4.Details
}

// List returns all recordings, the latest first. What counts is the order in
// which they were made, because the clock can have been wrong.
func (s *Service) List() ([]Recording, error) {
	entries, err := os.ReadDir(s.directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var recordings []Recording
	parts := map[string]int{}
	for _, entry := range entries {
		id, isRecording := strings.CutSuffix(entry.Name(), extension)
		name := namePattern.FindStringSubmatch(id)
		if !isRecording || name == nil || !entry.Type().IsRegular() {
			continue
		}
		recording, err := s.describe(id)
		if err != nil {
			// It was deleted in the meantime.
			continue
		}
		recording.Part = 1
		if name[2] != "" {
			recording.Part, _ = strconv.Atoi(name[2])
		}
		parts[name[1]]++
		recordings = append(recordings, recording)
	}
	for i := range recordings {
		if recordings[i].Part == 1 && parts[recordings[i].ID] == 1 {
			recordings[i].Part = 0
		}
	}
	slices.SortFunc(recordings, func(a, b Recording) int {
		return cmp.Or(cmp.Compare(b.order, a.order), b.Started.Compare(a.Started), strings.Compare(b.ID, a.ID))
	})
	return recordings, nil
}

func (s *Service) describe(id string) (Recording, error) {
	if busy, ok := s.busyRecording(id); ok {
		return busy, nil
	}
	path := s.path(id)
	info, err := os.Lstat(path)
	if err != nil {
		return Recording{}, err
	}
	recording := Recording{ID: id, Size: info.Size(), State: StateUnfinished}

	details, err := s.details(path, info)
	if err != nil {
		log.Debugln("unable to read the recording", id, err)
		recording.Started = info.ModTime()
		if started, err := time.ParseInLocation(nameFormat, id[:len(nameFormat)], time.Local); err == nil {
			recording.Started = started
		}
		return recording, nil
	}
	recording.Title = details.Title
	recording.Started = details.Created
	recording.Duration = details.Duration
	recording.order = details.Order
	if details.Finished {
		recording.State = StateReady
	}
	return recording, nil
}

func (s *Service) details(path string, info os.FileInfo) (mp4.Details, error) {
	s.knownMu.Lock()
	known, ok := s.known[path]
	s.knownMu.Unlock()
	if ok && known.size == info.Size() && known.changed.Equal(info.ModTime()) {
		return known.details, nil
	}

	file, err := os.Open(path) //nolint:gosec // G304: the name matches namePattern
	if err != nil {
		return mp4.Details{}, err
	}
	defer file.Close()
	details, err := mp4.ReadDetails(file)
	if err != nil {
		return mp4.Details{}, err
	}

	s.knownMu.Lock()
	defer s.knownMu.Unlock()
	s.known[path] = knownFile{size: info.Size(), changed: info.ModTime(), details: details}
	return details, nil
}

// path needs an id that matches namePattern.
func (s *Service) path(id string) string {
	return filepath.Join(s.directory, id+extension)
}

// find checks an id that comes from a request.
func (s *Service) find(id string) (string, error) {
	if !namePattern.MatchString(id) {
		return "", ErrNotFound
	}
	if _, busy := s.busyRecording(id); busy {
		return "", ErrBusy
	}
	path := s.path(id)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return "", ErrNotFound
	}
	return path, err
}

// Open opens a recording to read it. The caller closes the file.
func (s *Service) Open(id string) (*os.File, Recording, error) {
	// Asked first, because the files that need it are marked before that ends.
	isStarting := s.isStarting()
	path, err := s.find(id)
	if err != nil {
		return nil, Recording{}, err
	}
	recording, err := s.describe(id)
	if err != nil {
		return nil, Recording{}, err
	}
	if recording.State == StateRepairing || recording.State == StateRecording || (recording.State == StateUnfinished && isStarting) {
		return nil, Recording{}, ErrBusy
	}
	file, err := os.Open(path) //nolint:gosec // G304: find checked the name
	return file, recording, err
}

// Delete deletes a recording. A download that is under way still ends.
func (s *Service) Delete(id string) error {
	path, err := s.find(id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	s.knownMu.Lock()
	defer s.knownMu.Unlock()
	delete(s.known, path)
	return nil
}

// Disk returns the space on the disk that the recordings are on.
func (s *Service) Disk() (Disk, error) {
	return s.disk()
}

// showOf returns the name that all files of a stream have in common.
func showOf(id string) string {
	return namePattern.FindStringSubmatch(id)[1]
}

// keepLimit makes room for a recording that begins. It deletes the oldest ones
// while all of them take more space than the streamer allowed, with these
// exceptions: what is being recorded comes on top, because nobody knows how long
// it will get. The stream before it stays, so that a short test can't cost the
// show of last night. If that one takes more by itself, deleting others would not
// help. Files that this server didn't write are not counted.
func (s *Service) keepLimit(current string) error {
	limit := s.config.GetRecordingsLimit()
	if limit <= 0 {
		return nil
	}
	recordings, err := s.List()
	if err != nil {
		return err
	}

	// The latest is the first.
	var older []Recording
	var latest string
	var total int64
	for _, recording := range recordings {
		show := showOf(recording.ID)
		if recording.State != StateReady || recording.order == 0 || show == current {
			continue
		}
		if latest == "" {
			latest = show
		}
		total += recording.Size
		if show != latest {
			older = append(older, recording)
		}
	}
	kept := total
	for i := range older {
		kept -= older[i].Size
	}
	if kept > limit {
		return nil
	}

	for _, recording := range slices.Backward(older) {
		if total <= limit {
			break
		}
		if err := s.Delete(recording.ID); err != nil {
			return err
		}
		total -= recording.Size
		log.Infof("Deleted the recording %s, the oldest one, to stay within the limit of %d GB.", recording.ID, limit>>30)
	}
	return nil
}

// freeName returns the name for a stream that began at this time. No other file
// has it: the clock can have shown the same time before.
func (s *Service) freeName(started time.Time) (string, error) {
	entries, err := os.ReadDir(s.directory)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	for _, entry := range entries {
		if id := strings.TrimSuffix(entry.Name(), extension); namePattern.MatchString(id) {
			taken[showOf(id)] = true
		}
	}
	for ; ; started = started.Add(time.Second) {
		if name := started.Format(nameFormat); !taken[name] {
			return name, nil
		}
	}
}

// nextOrder returns a number that is higher than that of every recording.
func (s *Service) nextOrder() (uint64, error) {
	recordings, err := s.List()
	if err != nil {
		return 0, err
	}
	highest := uint64(0)
	for i := range recordings {
		highest = max(highest, recordings[i].order)
	}
	return highest + 1, nil
}

// repairAgain finishes the files that a show could not finish.
func (s *Service) repairAgain(ids []string) {
	var recordings []Recording
	for _, id := range ids {
		recording, err := s.describe(id)
		if err != nil {
			log.Debugln("The unfinished recording is gone:", err)
			continue
		}
		recordings = append(recordings, recording)
	}
	s.repair(recordings)
}

// repair finishes the recordings that were cut off, usually because the server
// stopped without warning. All of them are busy before it changes the first, so
// that none is changed while somebody downloads it.
func (s *Service) repair(recordings []Recording) {
	var ids []string
	defer func() {
		for _, id := range ids {
			s.partEnded(id)
		}
	}()
	for _, recording := range recordings {
		if recording.State != StateUnfinished {
			continue
		}
		recording.State = StateRepairing
		recording.Part = 0
		if s.setBusy(recording) {
			ids = append(ids, recording.ID)
		}
	}
	s.setStarting(false)
	for len(ids) > 0 {
		s.repairOne(ids[0])
		s.partEnded(ids[0])
		ids = ids[1:]
	}
}

func (s *Service) repairOne(id string) {
	path := s.path(id)
	err := repairFile(path)
	if errors.Is(err, mp4.ErrNoVideo) {
		log.Infof("Deleting the recording %s. It was cut off before there was any video in it.", id)
		err = os.Remove(path)
	} else if err == nil {
		log.Infof("The recording %s was cut off. It is repaired.", id)
	}
	switch {
	case err == nil, errors.Is(err, os.ErrNotExist):
	case errors.Is(err, mp4.ErrNotOurs):
		log.Debugf("Leaving the file %s alone: %v", id, err)
	default:
		log.Errorf("Unable to repair the recording %s: %v", id, err)
	}
}

func repairFile(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // G304: the name matches namePattern
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	return mp4.Repair(file, info.Size())
}
