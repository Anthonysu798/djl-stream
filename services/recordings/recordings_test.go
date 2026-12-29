package recordings

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nareix/joy5/av"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/recordings/mp4"
)

const (
	largeVideo = "0164001fffe1001a6764001facd9405005bb0110000003001000000303c0f183196001000468efbcb0fdf8f800"
	smallVideo = "0164001effe1001a6764001eacd940a02ff97011000003000100000300320f162d9601000468efbcb0fdf8f800"
	stereo     = "119056e500"
)

type testSettings struct {
	mu      sync.Mutex
	enabled bool
	limit   int64
	title   string
}

func (s *testSettings) GetRecordingsEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enabled
}

func (s *testSettings) GetRecordingsLimit() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.limit
}

func (s *testSettings) GetStreamTitle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.title
}

type testService struct {
	*Service
	t        *testing.T
	settings *testSettings

	diskMu sync.Mutex
	space  Disk
}

func newTestService(t *testing.T) *testService {
	t.Helper()
	settings := &testSettings{enabled: true, title: "Harbour Sessions"}
	ts := &testService{
		Service:  New(Deps{Settings: settings, Directory: filepath.Join(t.TempDir(), "recordings")}),
		t:        t,
		settings: settings,
		space:    Disk{FreeBytes: 100 << 30, TotalBytes: 200 << 30, ReservedBytes: 2 << 30},
	}
	ts.disk = func() (Disk, error) {
		ts.diskMu.Lock()
		defer ts.diskMu.Unlock()
		return ts.space, nil
	}
	return ts
}

func (ts *testService) setFree(bytes uint64) {
	ts.diskMu.Lock()
	defer ts.diskMu.Unlock()
	ts.space.FreeBytes = bytes
}

// wait returns once everything that was recorded so far is written.
func (ts *testService) wait() []Recording {
	ts.t.Helper()
	ts.running.Wait()
	return ts.list()
}

func (ts *testService) list() []Recording {
	ts.t.Helper()
	recordings, err := ts.List()
	if err != nil {
		ts.t.Fatal(err)
	}
	return recordings
}

func config(t *testing.T, kind int, value string) av.Packet {
	t.Helper()
	data, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return av.Packet{Type: kind, Data: data}
}

// broadcast sends video with 25 frames a second and a keyframe every second.
type broadcast struct {
	video string
	mute  bool
	// from is the time on the clock of the broadcasting software.
	from    time.Duration
	seconds int
	// size is the size of a frame.
	size int
}

func (b broadcast) send(t *testing.T, receive func(av.Packet)) {
	t.Helper()
	receive(config(t, av.H264DecoderConfig, b.video))
	b.frames(receive)
}

func (b broadcast) frames(receive func(av.Packet)) {
	size := max(b.size, 100)
	const sound = 1024 * time.Second / 48000
	next := b.from
	for i := range b.seconds * 25 {
		at := b.from + time.Duration(i)*40*time.Millisecond
		receive(av.Packet{Type: av.H264, IsKeyFrame: i%25 == 0, Time: at, CTime: 80 * time.Millisecond, Data: make([]byte, size)})
		for ; !b.mute && next <= at; next += sound {
			receive(av.Packet{Type: av.AAC, Time: next.Truncate(time.Millisecond), Data: []byte{1, 2, 3}})
		}
	}
}

// goLive connects with sound and sends a broadcast.
func (ts *testService) goLive(continues bool, b broadcast) func(av.Packet) {
	ts.t.Helper()
	receive := ts.Connect(continues, !b.mute)
	if !b.mute {
		receive(config(ts.t, av.AACDecoderConfig, stereo))
	}
	b.send(ts.t, receive)
	return receive
}

func isAbout(got time.Duration, seconds float64) bool {
	want := time.Duration(seconds * float64(time.Second))
	return (got - want).Abs() < 200*time.Millisecond
}

func TestShow(t *testing.T) {
	ts := newTestService(t)
	ts.goLive(false, broadcast{video: largeVideo, seconds: 10})
	ts.settings.mu.Lock()
	ts.settings.title = "Last title"
	ts.settings.mu.Unlock()
	ts.End()

	recordings := ts.wait()
	if len(recordings) != 1 {
		t.Fatalf("expected one recording, got %+v", recordings)
	}
	r := recordings[0]
	if r.State != StateReady || !isAbout(r.Duration, 10) || r.Title != "Last title" || r.Part != 0 || time.Since(r.Started) > time.Minute {
		t.Errorf("%+v", r)
	}
	info, err := os.Stat(ts.path(r.ID))
	if err != nil || info.Size() != r.Size {
		t.Errorf("%v %v", info, err)
	}
	// Windows has no such permissions.
	if err == nil && runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", info, err)
	}
	if warnings := ts.GetWarnings(); len(warnings) > 0 {
		t.Errorf("unexpected warnings: %+v", warnings)
	}
}

func TestNothingIsRecordedByDefault(t *testing.T) {
	ts := newTestService(t)
	ts.settings.enabled = false
	ts.goLive(false, broadcast{video: largeVideo, seconds: 5})
	ts.End()
	if recordings := ts.wait(); len(recordings) > 0 {
		t.Errorf("%+v", recordings)
	}
	if _, err := os.Stat(ts.directory); !errors.Is(err, os.ErrNotExist) {
		t.Error("the directory was created for nothing")
	}
}

func TestLostConnectionIsOneRecording(t *testing.T) {
	for name, from := range map[string]time.Duration{"clock starts again": 0, "clock goes on": 40 * time.Second, "clock is far ahead": 1000 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			ts := newTestService(t)
			old := ts.goLive(false, broadcast{video: largeVideo, seconds: 5, from: time.Hour})
			ts.goLive(true, broadcast{video: largeVideo, seconds: 5, from: from})
			// The last packet of the old connection can still be on its way.
			old(av.Packet{Type: av.H264, IsKeyFrame: true, Time: 2 * time.Hour, Data: []byte{1}})
			ts.End()

			recordings := ts.wait()
			if len(recordings) != 1 || !isAbout(recordings[0].Duration, 10) {
				t.Errorf("%+v", recordings)
			}
		})
	}
}

func TestAnotherFormatIsANumberedPart(t *testing.T) {
	ts := newTestService(t)
	ts.goLive(false, broadcast{video: largeVideo, seconds: 3})
	ts.goLive(true, broadcast{video: smallVideo, seconds: 4})
	ts.goLive(true, broadcast{video: smallVideo, seconds: 5, mute: true})
	ts.End()

	recordings := ts.wait()
	if len(recordings) != 3 {
		t.Fatalf("expected three parts, got %+v", recordings)
	}
	// The latest is the first.
	for i, seconds := range []float64{5, 4, 3} {
		r := recordings[i]
		if r.Part != 3-i || !isAbout(r.Duration, seconds) || r.State != StateReady {
			t.Errorf("part %d: %+v", 3-i, r)
		}
	}
	if first, last := recordings[2].ID, recordings[0].ID; last != first+"_part3" {
		t.Errorf("the names are %s and %s", first, last)
	}
}

func TestSoundThatIsDescribedLate(t *testing.T) {
	ts := newTestService(t)
	receive := ts.Connect(false, true)
	receive(config(t, av.H264DecoderConfig, largeVideo))
	broadcast{seconds: 1, mute: true}.frames(receive)
	receive(config(t, av.AACDecoderConfig, stereo))
	broadcast{seconds: 4, from: time.Second}.frames(receive)
	ts.End()

	if recordings := ts.wait(); len(recordings) != 1 || !isAbout(recordings[0].Duration, 5) {
		t.Errorf("%+v", recordings)
	}
}

func TestTurnedOnAndOffDuringAStream(t *testing.T) {
	ts := newTestService(t)
	ts.settings.enabled = false
	receive := ts.goLive(false, broadcast{video: largeVideo, seconds: 3})

	ts.settings.enabled = true
	ts.SettingsChanged()
	broadcast{seconds: 4, from: 3 * time.Second}.frames(receive)
	ts.settings.enabled = false
	ts.SettingsChanged()
	broadcast{seconds: 3, from: 7 * time.Second}.frames(receive)

	if recordings := ts.wait(); len(recordings) != 1 || !isAbout(recordings[0].Duration, 4) {
		t.Errorf("%+v", recordings)
	}
}

func TestStopFinishesTheRecording(t *testing.T) {
	ts := newTestService(t)
	receive := ts.goLive(false, broadcast{video: largeVideo, seconds: 3})
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	ts.Stop(ctx)
	broadcast{seconds: 3, from: 3 * time.Second}.frames(receive)

	if recordings := ts.list(); len(recordings) != 1 || recordings[0].State != StateReady || !isAbout(recordings[0].Duration, 3) {
		t.Errorf("%+v", recordings)
	}
}

// waitLimit ends a test that waits for something that never happens. It is that
// long because of slow machines.
const waitLimit = 20 * time.Second

func waitFor(t *testing.T, what string, isTrue func() bool) {
	t.Helper()
	for deadline := time.Now().Add(waitLimit); !isTrue(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for " + what)
		}
	}
}

func hasWarning(ts *testService, code models.ServerWarningCode) bool {
	for _, warning := range ts.GetWarnings() {
		if warning.Code == code {
			return true
		}
	}
	return false
}

// startOf returns how long the part before the first video is.
func startOf(content []byte) int {
	return bytes.Index(content, []byte("moof")) - 4
}

func TestCutOffRecordingIsRepaired(t *testing.T) {
	before := newTestService(t)
	receive := before.goLive(false, broadcast{video: largeVideo, seconds: 5})
	waitFor(t, "the recording", func() bool { r := before.list(); return len(r) == 1 && isAbout(r[0].Duration, 4) })
	busy := before.list()[0]
	if busy.State != StateRecording {
		t.Errorf("%+v", busy)
	}

	// What a server that starts again finds.
	after := newTestService(t)
	if err := os.MkdirAll(after.directory, 0o700); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(before.path(busy.ID))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		busy.ID:                     content,
		"2026-01-01_10-00-00":       content[:startOf(content)],
		"2026-01-01_10-00-00_part2": make([]byte, 1<<20),
	}
	for id, content := range files {
		if err := os.WriteFile(after.path(id), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	after.Start()
	recordings := after.wait()
	if len(recordings) != 2 {
		t.Fatalf("expected the recording and the damaged file, got %+v", recordings)
	}
	if r := recordings[0]; r.ID != busy.ID || r.State != StateReady || !isAbout(r.Duration, 4) || r.Title != "Harbour Sessions" {
		t.Errorf("%+v", r)
	}
	if r := recordings[1]; r.State != StateUnfinished || r.Started.Year() != 2026 || r.Size != 1<<20 {
		t.Errorf("%+v", r)
	}
	receive(av.Packet{})
	before.End()
	before.wait()
}

func TestRecordingStopsBeforeTheDiskIsFull(t *testing.T) {
	ts := newTestService(t)
	ts.setFree(1 << 30)
	if !hasWarning(ts, models.WarningRecordingDiskFull) {
		t.Error("expected a warning before the stream")
	}

	receive := ts.goLive(false, broadcast{video: largeVideo, seconds: 3})
	waitFor(t, "the warning", func() bool { return ts.isDiskFull() })
	if recordings := ts.list(); len(recordings) > 0 || !hasWarning(ts, models.WarningRecordingDiskFull) {
		t.Errorf("%+v", recordings)
	}

	// The next stream goes on by itself once there is space.
	ts.End()
	ts.wait()
	ts.setFree(100 << 30)
	ts.goLive(false, broadcast{video: largeVideo, seconds: 3})
	receive(av.Packet{})
	ts.End()
	if recordings := ts.wait(); len(recordings) != 1 || hasWarning(ts, models.WarningRecordingDiskFull) {
		t.Errorf("%+v", recordings)
	}
}

func TestShowGoesOnAfterAFullDisk(t *testing.T) {
	ts := newTestService(t)
	r := &show{service: ts.Service, queue: newQueue(), name: "2026-12-24_19-30-05"}
	ts.onAir = true
	r.handle(&item{connected: true})
	video := broadcast{video: largeVideo, seconds: 3, mute: true}
	video.send(t, r.now)

	ts.setFree(1 << 30)
	r.lastCheck = time.Time{}
	r.checkDisk()
	if r.current != nil || !ts.isDiskFull() || r.retryAt.IsZero() {
		t.Fatal("the recording should have stopped")
	}

	// Barely enough space would only fill up again.
	r.retryAt = time.Time{}
	ts.setFree(2<<30 + 1)
	video.send(t, r.now)
	if r.current != nil {
		t.Fatal("the recording should wait for more space")
	}

	r.retryAt = time.Time{}
	ts.setFree(10 << 30)
	video.send(t, r.now)
	r.finishPart()
	if recordings := ts.list(); len(recordings) != 2 || recordings[0].Part != 2 || ts.isDiskFull() {
		t.Errorf("%+v", recordings)
	}
}

func TestLimitDeletesTheOldest(t *testing.T) {
	ts := newTestService(t)
	ts.settings.limit = 15_000 // Enough for one of these recordings.
	if err := os.MkdirAll(ts.directory, 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(ts.directory, "my own video.mp4")
	if err := os.WriteFile(foreign, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}

	ts.goLive(false, broadcast{video: largeVideo, seconds: 2})
	ts.End()
	ts.wait()
	// The last stream stays, and so do all parts of the one that is recorded.
	ts.goLive(false, broadcast{video: largeVideo, seconds: 2})
	ts.End()
	ts.wait()
	ts.goLive(false, broadcast{video: largeVideo, seconds: 2})
	ts.goLive(true, broadcast{video: smallVideo, seconds: 2})
	ts.End()
	recordings := ts.wait()
	if len(recordings) != 3 || recordings[0].Part != 2 || recordings[1].Part != 1 {
		t.Errorf("%+v", recordings)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Error("a file that is not a recording was deleted:", err)
	}
}

func TestNamesFromRequests(t *testing.T) {
	ts := newTestService(t)
	receive := ts.goLive(false, broadcast{video: largeVideo, seconds: 3})
	waitFor(t, "the recording", func() bool { return len(ts.list()) == 1 })
	id := ts.list()[0].ID
	if _, _, err := ts.Open(id); !errors.Is(err, ErrBusy) {
		t.Error("a file that is being written was opened:", err)
	}
	if err := ts.Delete(id); !errors.Is(err, ErrBusy) {
		t.Error("a file that is being written was deleted:", err)
	}
	receive(av.Packet{})
	ts.End()
	ts.wait()

	secret := filepath.Join(filepath.Dir(ts.directory), "2026-01-01_10-00-00.mp4")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, ts.path("2026-01-01_10-00-00")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"", ".", "..", "../2026-01-01_10-00-00", "2026-01-01_10-00-00", id + ".mp4", id + "/", "/" + id, id + "\x00", id + "\n",
		"..%2f2026-01-01_10-00-00", `..\2026-01-01_10-00-00`, "2027-01-01_10-00-00",
	} {
		if _, _, err := ts.Open(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("%q was opened: %v", name, err)
		}
		if err := ts.Delete(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("%q was deleted: %v", name, err)
		}
	}
	if len(ts.list()) != 1 {
		t.Error("a link is not a recording")
	}

	file, recording, err := ts.Open(id)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	if recording.ID != id {
		t.Errorf("%+v", recording)
	}
	if err := ts.Delete(id); err != nil {
		t.Error(err)
	}
	if err := ts.Delete(id); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

func TestFailureDoesNotStopTheShow(t *testing.T) {
	ts := newTestService(t)
	r := &show{service: ts.Service, queue: newQueue(), name: "2026-12-24_19-30-05"}
	ts.onAir = true
	video := broadcast{video: largeVideo, seconds: 3, mute: true}
	r.handle(&item{connected: true})
	video.send(t, r.now)
	r.current.file.Close()
	broadcast{from: 3 * time.Second, seconds: 3, mute: true}.frames(r.now)
	if r.current != nil || !hasWarning(ts, models.WarningRecordingFailed) {
		t.Error("expected a warning")
	}

	r.retryAt = time.Time{}
	video.send(t, r.now)
	r.finishPart()
	recordings := ts.list()
	if len(recordings) != 2 || recordings[0].State != StateReady || recordings[1].State != StateUnfinished {
		t.Fatalf("%+v", recordings)
	}
	ts.repairAgain(r.unfinished)
	if recordings := ts.list(); recordings[1].State != StateReady {
		t.Errorf("%+v", recordings)
	}
}

func TestSlowDiskLeavesOutVideo(t *testing.T) {
	ts := newTestService(t)
	blocked := make(chan struct{})
	goOn := sync.OnceFunc(func() { close(blocked) })
	free := ts.disk
	ts.disk = func() (Disk, error) {
		<-blocked
		return free()
	}
	// Three times as much as fits into memory. None of it waits.
	tooLate := time.AfterFunc(waitLimit, func() {
		t.Error("the broadcaster has to wait for the disk")
		goOn()
	})
	receive := ts.goLive(false, broadcast{video: largeVideo, seconds: 96, size: 40 << 10, mute: true})
	tooLate.Stop()
	ts.mu.Lock()
	queue := ts.show.queue
	ts.mu.Unlock()
	if !queue.isBehind() || queue.bytes > queueLimit {
		t.Errorf("the queue has %d bytes", queue.bytes)
	}

	goOn()
	waitFor(t, "the disk to catch up", func() bool {
		queue.mu.Lock()
		defer queue.mu.Unlock()
		return queue.bytes == 0
	})
	broadcast{seconds: 5, from: 96 * time.Second, size: 1000, mute: true}.frames(receive)
	ts.End()
	recordings := ts.wait()
	if len(recordings) != 1 || recordings[0].State != StateReady {
		t.Fatalf("%+v", recordings)
	}
	// What fit into memory, and what came after, without a pause.
	if d := recordings[0].Duration; d < 36*time.Second || d > 40*time.Second {
		t.Errorf("the recording has %s", d)
	}
	if !hasWarning(ts, models.WarningRecordingGap) {
		t.Error("expected a warning")
	}
}

func TestReserve(t *testing.T) {
	for total, want := range map[uint64]uint64{
		1 << 30:    500 << 20,
		20 << 30:   1 << 30,
		1000 << 30: 2 << 30,
	} {
		if got := reserveOf(total); got != want {
			t.Errorf("%d GB: got %d MB, want %d MB", total>>30, got>>20, want>>20)
		}
	}
}

func TestAudioLength(t *testing.T) {
	const rate = 48000
	for arrived, want := range map[int64]int64{
		1024: 1024, 1000: 1024, 1100: 1024, // Rounded to a millisecond.
		1024 + 200: 1040, 1024 - 200: 1008, // The clocks differ.
		1024 + rate: 1024 + rate, -5000: 1, // A gap and a jump back.
	} {
		if got := audioLength(arrived, rate); got != want {
			t.Errorf("%d: got %d, want %d", arrived, got, want)
		}
	}
}

func TestSoundStaysWithThePicture(t *testing.T) {
	// The software samples sound a little slower than it says. The difference
	// must not add up.
	ts := newTestService(t)
	receive := ts.Connect(false, true)
	receive(config(t, av.AACDecoderConfig, stereo))
	receive(config(t, av.H264DecoderConfig, largeVideo))
	const minutes = 10
	sound := 1024 * time.Second / 48000 * 1002 / 1000
	next := time.Duration(0)
	for i := range minutes * 60 * 25 {
		at := time.Duration(i) * 40 * time.Millisecond
		receive(av.Packet{Type: av.H264, IsKeyFrame: i%50 == 0, Time: at, Data: []byte{1}})
		for ; next <= at; next += sound {
			receive(av.Packet{Type: av.AAC, Time: next.Truncate(time.Millisecond), Data: []byte{1}})
		}
	}
	ts.End()
	recordings := ts.wait()
	if len(recordings) != 1 || (recordings[0].Duration-minutes*time.Minute).Abs() > 60*time.Millisecond {
		t.Errorf("%+v", recordings)
	}
}

func TestDetailsAreReadOnce(t *testing.T) {
	ts := newTestService(t)
	ts.goLive(false, broadcast{video: largeVideo, seconds: 2})
	ts.End()
	id := ts.wait()[0].ID
	path := ts.path(id)
	ts.known[path] = knownFile{size: ts.known[path].size, changed: ts.known[path].changed, details: mp4.Details{Info: mp4.Info{Title: "known"}}}
	if got := ts.list()[0].Title; got != "known" {
		t.Errorf("the file was read again: %q", got)
	}
	if err := os.Chtimes(path, time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := ts.list()[0].Title; !strings.HasPrefix(got, "Harbour") {
		t.Errorf("the file changed, but was not read again: %q", got)
	}
}
