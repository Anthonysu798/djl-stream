package admin

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/services/recordings"
)

const recordingID = "2026-12-24_19-30-05"

func newRecordingsAdmin(t *testing.T) (*Admin, string) {
	t.Helper()
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, recordingID+".mp4"), []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	repository := testAdmin.configRepository
	t.Cleanup(func() {
		_ = repository.SetRecordingsEnabled(false)
		_ = repository.SetRecordingsLimit(0)
	})
	return &Admin{
		configRepository: repository,
		recordings:       recordings.New(recordings.Deps{Settings: repository, Directory: directory}),
	}, directory
}

func TestGetRecordings(t *testing.T) {
	admin, _ := newRecordingsAdmin(t)
	recorder := httptest.NewRecorder()
	admin.GetRecordings(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/recordings", nil))

	var response struct {
		Recordings []map[string]any `json:"recordings"`
		Disk       map[string]int64 `json:"disk"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	// It is no video, so all that is known is the name.
	if len(response.Recordings) != 1 || response.Recordings[0]["id"] != recordingID || response.Recordings[0]["state"] != "unfinished" {
		t.Errorf("%+v", response.Recordings)
	}
	if response.Disk["freeBytes"] <= 0 || response.Disk["reservedBytes"] <= 0 {
		t.Errorf("%+v", response.Disk)
	}
}

func TestDownloadRecording(t *testing.T) {
	admin, _ := newRecordingsAdmin(t)
	request := httptest.NewRequest(http.MethodGet, "/api/admin/recordings/"+recordingID, nil)
	request.Header.Set("Range", "bytes=4-6")
	recorder := httptest.NewRecorder()
	admin.DownloadRecording(recorder, request, recordingID)

	if recorder.Code != http.StatusPartialContent || recorder.Body.String() != "456" || recorder.Header().Get("Content-Range") != "bytes 4-6/10" {
		t.Errorf("%d %q %v", recorder.Code, recorder.Body, recorder.Header())
	}
	for name, want := range map[string]string{
		"Content-Type":           "video/mp4",
		"X-Content-Type-Options": "nosniff",
		"Content-Disposition":    "attachment; filename=" + recordingID + ".mp4",
	} {
		if got := recorder.Header().Get(name); got != want {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}
	if !strings.Contains(recorder.Header().Get("Cache-Control"), "no-store") {
		t.Error("a proxy could keep the recording")
	}

	recorder = httptest.NewRecorder()
	admin.DownloadRecording(recorder, httptest.NewRequest(http.MethodGet, "/", nil), "../"+recordingID)
	if recorder.Code != http.StatusNotFound || strings.Contains(recorder.Body.String(), "/") {
		t.Errorf("%d %q", recorder.Code, recorder.Body)
	}
}

func TestDeleteRecording(t *testing.T) {
	admin, directory := newRecordingsAdmin(t)
	for _, want := range []int{http.StatusOK, http.StatusNotFound} {
		recorder := httptest.NewRecorder()
		admin.DeleteRecording(recorder, httptest.NewRequest(http.MethodDelete, "/", nil), recordingID)
		if recorder.Code != want {
			t.Errorf("got %d, want %d", recorder.Code, want)
		}
	}
	if entries, _ := os.ReadDir(directory); len(entries) > 0 {
		t.Error("the file is still there")
	}
}

func TestDownloadName(t *testing.T) {
	for title, want := range map[string]string{
		"":                               recordingID + ".mp4",
		"Sunday room: ambient / dub?":    "Sunday room ambient dub " + recordingID + ".mp4",
		"../../etc/passwd":               "etc passwd " + recordingID + ".mp4",
		"line\r\nSet-Cookie: a=b":        "lineSet-Cookie a=b " + recordingID + ".mp4",
		"\u202egpj.exe":                  "gpj.exe " + recordingID + ".mp4",
		"Dämmerung 夜":                    "Dämmerung 夜 " + recordingID + ".mp4",
		strings.Repeat("a", 500) + ".sh": strings.Repeat("a", 80) + " " + recordingID + ".mp4",
	} {
		got := downloadName(&recordings.Recording{ID: recordingID, Title: title})
		if got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
		_, fields, err := mime.ParseMediaType(mime.FormatMediaType("attachment", map[string]string{"filename": got}))
		if err != nil || fields["filename"] != got {
			t.Errorf("%q does not survive the header: %v %v", got, fields, err)
		}
	}
}

func TestRecordingSettings(t *testing.T) {
	admin, _ := newRecordingsAdmin(t)
	post := func(handler http.HandlerFunc, body string) int {
		recorder := httptest.NewRecorder()
		handler(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		return recorder.Code
	}
	for _, test := range []struct {
		handler http.HandlerFunc
		body    string
		want    int
	}{
		{admin.SetRecordingsEnabled, `{"value":true}`, http.StatusOK},
		{admin.SetRecordingsEnabled, `{"value":"yes"}`, http.StatusBadRequest},
		{admin.SetRecordingsEnabled, `{}`, http.StatusBadRequest},
		{admin.SetRecordingsLimit, `{"value":50}`, http.StatusOK},
		{admin.SetRecordingsLimit, `{"value":-1}`, http.StatusBadRequest},
		{admin.SetRecordingsLimit, `{"value":1.5}`, http.StatusBadRequest},
		{admin.SetRecordingsLimit, `{"value":"all"}`, http.StatusBadRequest},
	} {
		if got := post(test.handler, test.body); got != test.want {
			t.Errorf("%s: got %d, want %d", test.body, got, test.want)
		}
	}
	if !admin.configRepository.GetRecordingsEnabled() || admin.configRepository.GetRecordingsLimit() != 50<<30 {
		t.Error("the settings were not kept")
	}
}
