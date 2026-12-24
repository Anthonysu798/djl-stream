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
var namePattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2})(?:_part(\d{1,4}))?$`)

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
}

// knownFile keeps what was read from a file for as long as it doesn't change.
type knownFile struct {
	size    int64
	changed time.Time
	details mp4.Details
}

// List returns all recordings, the latest first.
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
		return cmp.Or(b.Started.Compare(a.Started), strings.Compare(b.ID, a.ID))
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
	path, err := s.find(id)
	if err != nil {
		return nil, Recording{}, err
	}
	recording, err := s.describe(id)
	if err != nil {
		return nil, Recording{}, err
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

// keepLimit deletes the oldest recordings while all of them take more space than
// the streamer allowed. It leaves the files of the current stream alone.
func (s *Service) keepLimit(current *show) {
	limit := s.config.GetRecordingsLimit()
	if limit <= 0 {
		return
	}
	recordings, err := s.List()
	if err != nil {
		log.Errorln("unable to list the recordings:", err)
		return
	}
	var total int64
	for i := range recordings {
		total += recordings[i].Size
	}
	for _, recording := range slices.Backward(recordings) {
		if total <= limit {
			return
		}
		if recording.State != StateReady || strings.HasPrefix(recording.ID, current.name) {
			continue
		}
		if err := s.Delete(recording.ID); err != nil {
			log.Errorln("unable to delete an old recording:", err)
			continue
		}
		total -= recording.Size
		log.Infof("Deleted the recording %s, the oldest one, to stay within the limit of %d GB.", recording.ID, limit>>30)
	}
}

// repairAgain finishes the files that a show could not finish.
func (s *Service) repairAgain(ids []string) {
	for _, id := range ids {
		recording, err := s.describe(id)
		if err != nil {
			log.Debugln("The unfinished recording is gone:", err)
			continue
		}
		if recording.State == StateUnfinished {
			recording.State = StateRepairing
			s.setBusy(recording)
			s.repair([]string{id})
		}
	}
}

// repair finishes the recordings that were cut off, usually because the server
// stopped without warning.
func (s *Service) repair(ids []string) {
	for _, id := range ids {
		path := s.path(id)
		err := repairFile(path)
		if errors.Is(err, mp4.ErrNoVideo) {
			log.Infof("Deleting the recording %s. It was cut off before there was any video in it.", id)
			err = os.Remove(path)
		} else if err == nil {
			log.Infof("The recording %s was cut off. It is repaired.", id)
		}
		if err != nil {
			log.Errorf("Unable to repair the recording %s: %v", id, err)
		}
		s.partEnded(id)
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
