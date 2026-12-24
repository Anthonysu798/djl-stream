package admin

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/recordings"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// GetRecordings lists the recordings and says how much space is left for more.
func (a *Admin) GetRecordings(w http.ResponseWriter, _ *http.Request) {
	list, err := a.recordings.List()
	if err != nil {
		writeRecordingError(w, err)
		return
	}

	response := generated.RecordingList{Recordings: make([]generated.Recording, 0, len(list))}
	for i := range list {
		response.Recordings = append(response.Recordings, describeRecording(&list[i]))
	}
	if disk, err := a.recordings.Disk(); err != nil {
		log.Debugln("unable to read the space on the disk:", err)
	} else {
		response.Disk = &struct {
			FreeBytes     int64 `json:"freeBytes"`
			ReservedBytes int64 `json:"reservedBytes"`
			TotalBytes    int64 `json:"totalBytes"`
		}{
			FreeBytes:     int64(disk.FreeBytes),     //nolint:gosec // G115: no disk is that large
			ReservedBytes: int64(disk.ReservedBytes), //nolint:gosec // G115: no disk is that large
			TotalBytes:    int64(disk.TotalBytes),    //nolint:gosec // G115: no disk is that large
		}
	}
	webutils.WriteResponse(w, response)
}

func describeRecording(recording *recordings.Recording) generated.Recording {
	description := generated.Recording{
		Id:              recording.ID,
		Title:           recording.Title,
		StartTime:       recording.Started,
		DurationSeconds: float32(recording.Duration.Seconds()),
		SizeBytes:       recording.Size,
		State:           generated.RecordingState(recording.State),
	}
	if recording.Part > 0 {
		description.Part = &recording.Part
	}
	return description
}

// DownloadRecording sends a recording as a file. It answers range requests.
func (a *Admin) DownloadRecording(w http.ResponseWriter, r *http.Request, id string) {
	file, recording, err := a.recordings.Open(id)
	if err != nil {
		writeRecordingError(w, err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		writeRecordingError(w, err)
		return
	}

	middleware.DisableCache(w)
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": downloadName(&recording)}))
	http.ServeContent(w, r, "", info.ModTime(), file)
}

// downloadName puts the title before the date. A title can have anything in it,
// a file name can't.
func downloadName(recording *recordings.Recording) string {
	const longestTitle = 80

	title := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		if strings.ContainsRune(`<>:"/\|?*%`, r) {
			return ' '
		}
		return r
	}, recording.Title)
	if runes := []rune(title); len(runes) > longestTitle {
		title = string(runes[:longestTitle])
	}
	title = strings.Trim(strings.Join(strings.Fields(title), " "), ". ")
	if title == "" {
		return recording.ID + ".mp4"
	}
	return title + " " + recording.ID + ".mp4"
}

// DeleteRecording deletes a recording for good.
func (a *Admin) DeleteRecording(w http.ResponseWriter, _ *http.Request, id string) {
	if err := a.recordings.Delete(id); err != nil {
		writeRecordingError(w, err)
		return
	}
	log.Infof("Deleted the recording %s, as asked for in the admin.", strconv.Quote(id))
	webutils.WriteSimpleResponse(w, true, "the recording was deleted")
}

func writeRecordingError(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "the recordings can't be read"
	switch {
	case errors.Is(err, recordings.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, recordings.ErrBusy):
		status, message = http.StatusConflict, err.Error()
	default:
		log.Errorln("unable to use the recordings:", err)
	}
	middleware.DisableCache(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(models.BaseAPIResponse{Message: message}); err != nil {
		log.Debugln(err)
	}
}

// SetRecordingsEnabled turns the recording of streams on or off.
func (a *Admin) SetRecordingsEnabled(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}
	configValue, success := getValueFromRequest(w, r)
	if !success {
		return
	}
	enabled, ok := configValue.Value.(bool)
	if !ok {
		webutils.WriteSimpleResponse(w, false, "recording is either true or false")
		return
	}
	if err := a.configRepository.SetRecordingsEnabled(enabled); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}
	a.recordings.SettingsChanged()

	webutils.WriteSimpleResponse(w, true, "recording of streams updated")
}

// SetRecordingsLimit sets how much space all recordings may take together.
func (a *Admin) SetRecordingsLimit(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}
	configValue, success := getValueFromRequest(w, r)
	if !success {
		return
	}
	gigabytes, ok := configValue.Value.(float64)
	if !ok {
		webutils.WriteSimpleResponse(w, false, "the limit has to be a number of gigabytes")
		return
	}
	if err := a.configRepository.SetRecordingsLimit(gigabytes); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	webutils.WriteSimpleResponse(w, true, "limit for recordings updated")
}
