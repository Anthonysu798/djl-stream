package recordings

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nareix/joy5/av"

	"github.com/Anthonysu798/djl-stream/models"
)

// placed is a frame in a file: when it plays, and when it really happened, which
// the tests write into it.
type placed struct {
	at, length, happened time.Duration
}

type fileContent struct {
	fragments    int
	video, audio []placed
}

// readFragments reads a recording through the small indexes, which are still in
// it once it is finished.
func readFragments(t *testing.T, path string) fileContent {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	u32 := func(at int) int { return int(binary.BigEndian.Uint32(b[at:])) }
	offset := 48
	offset += u32(offset)
	var content fileContent
	for offset+8 <= len(b) && string(b[offset+4:offset+8]) == "moof" {
		content.fragments++
		moof, end := offset, offset+u32(offset)
		for box := moof + 8; box < end; box += u32(box) {
			if string(b[box+4:box+8]) != "traf" {
				continue
			}
			track := u32(box + 8 + 12)
			start := box + 8 + 16
			units := binary.BigEndian.Uint64(b[start+12:])
			run := start + 20
			data := moof + u32(run+16)
			count, sample := u32(run+12), run+20
			scale, size, shift := time.Duration(48000), 8, time.Duration(0)
			if track == 1 {
				scale, size = 1000, 16
			}
			for range count {
				length := u32(sample)
				if track == 1 {
					shift = time.Duration(int32(u32(sample+12))) * time.Millisecond //nolint:gosec
				}
				p := placed{
					at:       time.Duration(units)*time.Second/scale + shift,
					length:   time.Duration(length) * time.Second / scale,
					happened: time.Duration(binary.BigEndian.Uint64(b[data:])),
				}
				if track == 1 {
					content.video = append(content.video, p)
				} else {
					content.audio = append(content.audio, p)
				}
				units += uint64(length)
				data += u32(sample + 4)
				sample += size
			}
		}
		offset = end + u32(end)
	}
	return content
}

// checkSync fails when a sound plays at another time than the picture it belongs
// to.
func (c fileContent) checkSync(t *testing.T, allowed time.Duration) {
	t.Helper()
	if len(c.audio) == 0 || len(c.video) == 0 {
		t.Fatalf("there are %d pictures and %d sounds", len(c.video), len(c.audio))
	}
	worst, i := time.Duration(0), 0
	for _, sound := range c.audio {
		for i+1 < len(c.video) && c.video[i+1].happened <= sound.happened {
			i++
		}
		picture := c.video[i]
		if gap := sound.happened - picture.happened; gap < 0 || gap > 50*time.Millisecond {
			continue
		}
		off := (sound.at - picture.at) - (sound.happened - picture.happened)
		if off.Abs() > worst.Abs() {
			worst = off
		}
	}
	if worst.Abs() > allowed {
		t.Errorf("sound and picture are apart by up to %s", worst)
	}
}

func stamp(happened time.Duration) []byte {
	return binary.BigEndian.AppendUint64(nil, uint64(happened)) //nolint:gosec
}

// timeline sends 25 pictures a second and sound in the order in which they
// happen, with the times that two clocks give them.
func timeline(receive func(av.Packet), length time.Duration, shown time.Duration, videoClock, audioClock func(time.Duration) time.Duration) {
	const sound = 1024 * time.Second / 48000
	next := time.Duration(0)
	for i := time.Duration(0); i*40*time.Millisecond < length; i++ {
		happened := i * 40 * time.Millisecond
		receive(av.Packet{Type: av.H264, IsKeyFrame: i%25 == 0, Time: videoClock(happened), CTime: shown, Data: stamp(happened + shown)})
		for ; next < happened+40*time.Millisecond; next += sound {
			receive(av.Packet{Type: av.AAC, Time: audioClock(next).Truncate(time.Millisecond), Data: stamp(next)})
		}
	}
}

func same(at time.Duration) time.Duration { return at }

func apart(by time.Duration) func(time.Duration) time.Duration {
	return func(at time.Duration) time.Duration { return at + by }
}

func (ts *testService) connectWithSound() func(av.Packet) {
	receive := ts.Connect(false, true)
	receive(config(ts.t, av.AACDecoderConfig, stereo))
	receive(config(ts.t, av.H264DecoderConfig, largeVideo))
	return receive
}

func (ts *testService) onlyRecording() (Recording, fileContent) {
	ts.t.Helper()
	ts.End()
	recordings := ts.wait()
	if len(recordings) != 1 || recordings[0].State != StateReady {
		ts.t.Fatalf("expected one complete recording, got %+v", recordings)
	}
	return recordings[0], readFragments(ts.t, ts.path(recordings[0].ID))
}

func TestPacedPacketsMakeFewFragments(t *testing.T) {
	ts := newTestService(t)
	receive := ts.connectWithSound()
	timeline(func(p av.Packet) {
		// A picture and its sound arrive together, and then nothing for a while.
		if p.Type == av.H264 {
			time.Sleep(200 * time.Microsecond)
		}
		receive(p)
	}, 20*time.Second, 0, same, same)

	recording, content := ts.onlyRecording()
	if !isAbout(recording.Duration, 20) {
		t.Errorf("%+v", recording)
	}
	if content.fragments > 22 {
		t.Errorf("20 seconds are in %d fragments", content.fragments)
	}
}

func TestPicturesShownBeforeTheirTurn(t *testing.T) {
	for _, shown := range []time.Duration{-80 * time.Millisecond, -time.Second, 200 * time.Millisecond, -2 * time.Hour} {
		t.Run(shown.String(), func(t *testing.T) {
			ts := newTestService(t)
			timeline(ts.connectWithSound(), 5*time.Second, shown, apart(time.Minute), apart(time.Minute-30*time.Millisecond))
			recording, content := ts.onlyRecording()
			if d := recording.Duration; d < 4*time.Second || d > 7*time.Second {
				t.Errorf("5 seconds became %s", d)
			}
			if len(content.audio) < 180 {
				t.Errorf("only %d sounds are left", len(content.audio))
			}
			if shown > -time.Hour {
				content.checkSync(t, 60*time.Millisecond)
			}
		})
	}
}

func TestClocksOfTheTracksAreApart(t *testing.T) {
	for _, by := range []time.Duration{15 * time.Second, -15 * time.Second, time.Hour, -time.Hour} {
		t.Run(by.String(), func(t *testing.T) {
			ts := newTestService(t)
			timeline(ts.connectWithSound(), 12*time.Second, 0, apart(2*time.Hour), apart(2*time.Hour+by))
			recording, content := ts.onlyRecording()
			if !isAbout(recording.Duration, 12) {
				t.Errorf("12 seconds became %s", recording.Duration)
			}
			content.checkSync(t, 60*time.Millisecond)
		})
	}
}

// Clocks that are set anew in the middle: the picture and the sound notice it a
// little apart.
func TestClockIsSetAnew(t *testing.T) {
	for _, step := range []time.Duration{-3 * time.Second, -9 * time.Second, -500 * time.Millisecond, 20 * time.Second, -time.Hour, 9990 * time.Millisecond} {
		for name, soundLater := range map[string]time.Duration{"together": 0, "sound later": 60 * time.Millisecond, "sound first": -60 * time.Millisecond} {
			t.Run(fmt.Sprintf("%s %s", step, name), func(t *testing.T) {
				clock := func(from time.Duration) func(time.Duration) time.Duration {
					return func(at time.Duration) time.Duration {
						if at >= from {
							return 2*time.Hour + at + step
						}
						return 2*time.Hour + at
					}
				}
				ts := newTestService(t)
				timeline(ts.connectWithSound(), 12*time.Second, 0, clock(5*time.Second), clock(5*time.Second+soundLater))
				recording, content := ts.onlyRecording()
				most := 13500 * time.Millisecond
				if step > 0 && step < 10*time.Second {
					most += step // A pause of that length is possible, and stays.
				}
				if d := recording.Duration; d < 11800*time.Millisecond || d > most {
					t.Errorf("12 seconds became %s", d)
				}
				squeezed := 0
				for _, picture := range content.video {
					if picture.length < 20*time.Millisecond {
						squeezed++
					}
				}
				if squeezed > 3 {
					t.Errorf("%d pictures are squeezed together", squeezed)
				}
				// Right at the step they can be apart.
				content.after(6*time.Second).checkSync(t, 60*time.Millisecond)
			})
		}
	}
}

// Any number of steps, of any size, in any order.
func TestClockWithManySteps(t *testing.T) {
	for seed := range uint64(150) {
		random := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec
		var picture, sound []time.Duration
		var sizes []time.Duration
		var pauses time.Duration
		for at := 3 * time.Second; at < 55*time.Second; at += time.Duration(2000+random.IntN(8000)) * time.Millisecond {
			size := time.Duration(random.IntN(60_000)-30_000) * time.Millisecond
			sizes = append(sizes, size)
			picture = append(picture, at)
			sound = append(sound, at+time.Duration(random.IntN(160)-80)*time.Millisecond)
			if size > 0 && size < 10100*time.Millisecond {
				pauses += size
			}
		}
		clock := func(from []time.Duration) func(time.Duration) time.Duration {
			return func(at time.Duration) time.Duration {
				sent := 5*time.Hour + at
				for i := range from {
					if at >= from[i] {
						sent += sizes[i]
					}
				}
				return sent
			}
		}
		ts := newTestService(t)
		timeline(ts.connectWithSound(), time.Minute, 0, clock(picture), clock(sound))
		recording, content := ts.onlyRecording()
		if d := recording.Duration; d < 59*time.Second || d > time.Minute+pauses+time.Duration(len(sizes))*1100*time.Millisecond {
			t.Errorf("seed %d: a minute with %s of pauses became %s", seed, pauses, d)
		}
		if lost := time.Minute*48000/1024/time.Second - time.Duration(len(content.audio)); int(lost) > 60*len(sizes) {
			t.Errorf("seed %d: %d sounds were lost at %d steps", seed, lost, len(sizes))
		}
		content.after(56*time.Second).checkSync(t, 60*time.Millisecond)
		if t.Failed() {
			t.Fatalf("seed %d, steps %v, sound at %v", seed, sizes, sound)
		}
	}
}

func (c fileContent) after(happened time.Duration) fileContent {
	early := func(p placed) bool { return p.happened < happened }
	return fileContent{video: slices.DeleteFunc(slices.Clone(c.video), early), audio: slices.DeleteFunc(slices.Clone(c.audio), early)}
}

func TestSyncOverALongFile(t *testing.T) {
	// Two hours, in which the clock is set back by three seconds every five
	// minutes, and the sound runs a little fast.
	clock := func(rate float64) func(time.Duration) time.Duration {
		return func(at time.Duration) time.Duration {
			steps := at / (5 * time.Minute)
			return time.Hour + time.Duration(float64(at)*rate) - steps*3*time.Second
		}
	}
	ts := newTestService(t)
	r := &show{service: ts.Service, queue: newQueue(), name: "2026-12-24_19-30-05"}
	ts.onAir = true
	r.packet(config(t, av.AACDecoderConfig, stereo))
	r.packet(config(t, av.H264DecoderConfig, largeVideo))
	timeline(r.packet, 2*time.Hour, 0, clock(1), clock(1.000005))
	r.finishPart()
	recording := ts.list()[0]
	if d := recording.Duration; d < 2*time.Hour-time.Second || d > 2*time.Hour+3*time.Second {
		t.Errorf("two hours became %s", d)
	}
	readFragments(t, ts.path(recording.ID)).checkSync(t, 100*time.Millisecond)
}

// record makes a complete recording that is as large as asked for, at a time.
func (ts *testService) record(at time.Time, size int) Recording {
	ts.t.Helper()
	ts.now = func() time.Time { return at }
	defer func() { ts.now = time.Now }()
	known := map[string]bool{}
	for _, r := range ts.list() {
		known[r.ID] = true
	}
	ts.goLive(false, broadcast{video: largeVideo, seconds: 1, size: size / 25, mute: true})
	ts.End()
	for _, r := range ts.wait() {
		if !known[r.ID] {
			return r
		}
	}
	ts.t.Fatal("nothing was recorded")
	return Recording{}
}

func (ts *testService) ids() []string {
	var ids []string
	for _, r := range ts.list() {
		ids = append(ids, r.ID)
	}
	return ids
}

func TestLimitDeletesOnlyWhenThatHelps(t *testing.T) {
	const mb = 1 << 20
	day := time.Date(2026, 12, 1, 20, 0, 0, 0, time.Local)
	for name, test := range map[string]struct {
		before []int // Sizes, the oldest first.
		limit  int64
		now    int
		kept   int // How many of before are left.
	}{
		"room for all":                       {[]int{mb, mb, mb}, 10 * mb, mb, 3},
		"the oldest goes":                    {[]int{4 * mb, 4 * mb, 4 * mb}, 10 * mb, mb, 2},
		"a long show costs nothing else":     {[]int{mb, mb, mb}, 10 * mb, 12 * mb, 3},
		"the last one is over it by itself":  {[]int{mb, mb, 12 * mb}, 10 * mb, mb, 3},
		"the last one stays, whatever comes": {[]int{4 * mb, 9 * mb}, 10 * mb, mb, 1},
	} {
		t.Run(name, func(t *testing.T) {
			ts := newTestService(t)
			var ids []string
			for i, size := range test.before {
				ids = append(ids, ts.record(day.AddDate(0, 0, i), size).ID)
			}
			ts.settings.limit = test.limit
			current := ts.record(day.AddDate(0, 0, 10), test.now)
			want := append(slices.Clone(ids[len(ids)-test.kept:]), current.ID)
			got := ts.ids()
			slices.Reverse(got)
			if !slices.Equal(got, want) {
				t.Errorf("left are %q, want %q", got, want)
			}
		})
	}
}

func TestLongShowDoesNotDeleteOthers(t *testing.T) {
	ts := newTestService(t)
	const mb = 1 << 20
	ts.record(time.Date(2026, 12, 1, 20, 0, 0, 0, time.Local), mb)
	ts.record(time.Date(2026, 12, 2, 20, 0, 0, 0, time.Local), mb)
	ts.settings.limit = 5 * mb

	r := &show{service: ts.Service, queue: newQueue(), name: "2026-12-24_19-30-05"}
	ts.onAir = true
	broadcast{video: largeVideo, seconds: 10, size: 8 * mb / 250, mute: true}.send(t, r.packet)
	r.lastCheck = time.Time{}
	r.checkDisk()
	r.finishPart()
	if got := ts.ids(); len(got) != 3 {
		t.Errorf("left are %q", got)
	}
}

func TestLimitAndAWrongClock(t *testing.T) {
	ts := newTestService(t)
	const mb = 1 << 20
	first := ts.record(time.Date(2026, 12, 1, 20, 0, 0, 0, time.Local), 4*mb)
	second := ts.record(time.Date(2026, 12, 2, 20, 0, 0, 0, time.Local), 4*mb)
	// A computer without a battery for its clock starts in the past.
	third := ts.record(time.Date(2000, 1, 1, 0, 0, 30, 0, time.Local), 4*mb)
	ts.settings.limit = 10 * mb
	fourth := ts.record(time.Date(2000, 1, 1, 0, 0, 30, 0, time.Local), 4*mb)

	if got := ts.ids(); !slices.Equal(got, []string{fourth.ID, third.ID, second.ID}) {
		t.Errorf("left are %q. In order there were %s %s %s %s", got, first.ID, second.ID, third.ID, fourth.ID)
	}
	if fourth.Part != 0 || strings.Contains(fourth.ID, "part") {
		t.Errorf("another stream at the same time is not a part: %+v", fourth)
	}
}

func TestFilesOfOthersStay(t *testing.T) {
	// The files of a user can have a name like ours. Neither the start nor the
	// limit may touch them.
	ts := newTestService(t)
	ours := ts.record(time.Now(), 1<<20)
	complete, err := os.ReadFile(ts.path(ours.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.Delete(ours.ID); err != nil {
		t.Fatal(err)
	}
	foreign := map[string][]byte{
		"2020-01-01_10-00-00": []byte("my notes about the show"),
		"2020-01-01_11-00-00": {},
		"2020-01-01_12-00-00": append([]byte("\x00\x00\x00\x20ftypisom\x00\x00\x02\x00isomiso6avc1mp41\x00\x00\x00\x10free"), make([]byte, 500)...),
		"2020-01-01_13-00-00": append(bytes.Clone(complete[:32]), "\x00\x00\x00\x10free\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x08moov"...),
	}
	for id, content := range foreign {
		if err := os.WriteFile(ts.path(id), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	after := New(Deps{Settings: ts.settings, Directory: ts.directory})
	after.Start()
	after.running.Wait()
	ts.settings.limit = 1
	ts.record(time.Now(), 1<<20)
	for id, content := range foreign {
		if got, err := os.ReadFile(ts.path(id)); err != nil || !bytes.Equal(got, content) {
			t.Errorf("%s was changed: %d bytes, %v", id, len(got), err)
		}
	}
}

func TestTinyPacketsAreLimited(t *testing.T) {
	q := newQueue()
	data := []byte{1}
	for i := range 1_000_000 {
		q.push(nil, av.Packet{Type: av.H264, IsKeyFrame: true, Data: data, Time: time.Duration(i)})
	}
	for range 1000 {
		q.push(nil, av.Packet{Type: av.H264DecoderConfig, Data: data})
		q.push(nil, av.Packet{Type: av.AACDecoderConfig, Data: data})
	}
	if n := cap(q.items); n > 200_000 {
		t.Errorf("%d packets of a byte wait in memory", n)
	}
}

// A flood of sound with one and the same time.
func TestFragmentsHaveALimit(t *testing.T) {
	ts := newTestService(t)
	r := &show{service: ts.Service, queue: newQueue(), name: "2026-12-24_19-30-05"}
	ts.onAir = true
	r.packet(config(t, av.AACDecoderConfig, stereo))
	r.packet(config(t, av.H264DecoderConfig, largeVideo))
	r.packet(av.Packet{Type: av.H264, IsKeyFrame: true, Data: stamp(0)})
	for range 60_000 {
		r.packet(av.Packet{Type: av.AAC, Data: stamp(0)})
	}
	r.finishPart()
	_, content := ts.onlyRecording()
	if n := len(content.audio) / content.fragments; n > mostSamples {
		t.Errorf("there are %d sounds in a fragment", n)
	}
}

func TestRecordingThatIsOffCostsNothing(t *testing.T) {
	ts := newTestService(t)
	ts.settings.enabled = false
	receive := ts.Connect(false, true)
	packet := av.Packet{Type: av.H264, Data: make([]byte, 1000)}

	if n := testing.AllocsPerRun(1000, func() { receive(packet) }); n > 0 {
		t.Errorf("%v allocations for every packet", n)
	}
	// Nobody else can hold up the broadcaster.
	ts.mu.Lock()
	defer ts.mu.Unlock()
	done := make(chan struct{})
	go func() { receive(packet); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("a packet waits for a lock")
	}
}

func BenchmarkPacket(b *testing.B) {
	for _, enabled := range []bool{false, true} {
		b.Run(fmt.Sprintf("recording=%t", enabled), func(b *testing.B) {
			s := New(Deps{Settings: &testSettings{enabled: enabled}, Directory: b.TempDir()})
			receive := s.Connect(false, false)
			packet := av.Packet{Type: av.H264, Data: make([]byte, 1000)}
			b.ReportAllocs()
			for b.Loop() {
				receive(packet)
			}
			b.StopTimer()
			s.End()
			s.running.Wait()
		})
	}
}

func TestManyParts(t *testing.T) {
	ts := newTestService(t)
	r := &show{service: ts.Service, queue: newQueue(), name: "2026-12-24_19-30-05", parts: 9999}
	ts.onAir = true
	broadcast{video: largeVideo, seconds: 2, mute: true}.send(t, r.packet)
	r.finishPart()
	if got := ts.list(); len(got) != 1 || got[0].Part != 10000 {
		t.Errorf("%+v", got)
	}
}

func TestStartDoesNotWaitForTheDisk(t *testing.T) {
	ts := newTestService(t)
	ts.record(time.Now(), 1<<20)
	after := New(Deps{Settings: ts.settings, Directory: ts.directory})
	// Reading what is in a file needs this lock.
	after.knownMu.Lock()
	started := make(chan struct{})
	go func() { after.Start(); close(started) }()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Error("the server waits until the recordings are read")
	}
	after.knownMu.Unlock()
	after.running.Wait()
}

type hookedSettings struct {
	*testSettings
	onTitle func()
}

func (s hookedSettings) GetStreamTitle() string {
	s.onTitle()
	return s.testSettings.GetStreamTitle()
}

func TestFileIsBusyFromTheStart(t *testing.T) {
	ts := newTestService(t)
	checked := false
	ts.config = hookedSettings{ts.settings, func() {
		files, _ := filepath.Glob(filepath.Join(ts.directory, "*"+extension))
		for _, file := range files {
			checked = true
			if _, busy := ts.busyRecording(strings.TrimSuffix(filepath.Base(file), extension)); !busy {
				t.Error("the file is there, but nothing says that it is being written")
			}
		}
	}}
	ts.goLive(false, broadcast{video: largeVideo, seconds: 2})
	ts.End()
	ts.running.Wait()
	if !checked {
		t.Error("no file was seen")
	}
}

func TestRecordingGoesOnAfterACrash(t *testing.T) {
	ts := newTestService(t)
	ts.retryAfter = 10 * time.Millisecond
	crashes := 2
	ts.config = hookedSettings{ts.settings, func() {
		if crashes--; crashes >= 0 {
			panic("a mistake in the recorder") //nolint:forbidigo
		}
	}}
	receive := ts.goLive(false, broadcast{video: largeVideo, seconds: 2})
	waitFor(t, "the warning", func() bool { return hasWarning(ts, models.WarningRecordingFailed) })
	for i := range 5 {
		time.Sleep(20 * time.Millisecond)
		broadcast{seconds: 2, from: time.Duration(i+1) * 2 * time.Second}.frames(receive)
	}
	ts.End()
	ts.running.Wait()
	if recordings := ts.list(); len(recordings) == 0 || recordings[0].State != StateReady || recordings[0].Duration < time.Second {
		t.Errorf("nothing was recorded after the crash: %+v", recordings)
	}
}

func TestNameThatIsTaken(t *testing.T) {
	ts := newTestService(t)
	at := time.Date(2026, 12, 24, 19, 30, 5, 0, time.Local)
	if err := os.MkdirAll(ts.directory, 0o700); err != nil {
		t.Fatal(err)
	}
	name := at.Format(nameFormat)
	for part := range 120 {
		id := name
		if part > 0 {
			id = fmt.Sprintf("%s_part%d", name, part+1)
		}
		if err := os.WriteFile(ts.path(id), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	recording := ts.record(at, 1<<20)
	if recording.State != StateReady || strings.HasPrefix(recording.ID, name) {
		t.Errorf("%+v", recording)
	}
	if hasWarning(ts, models.WarningRecordingFailed) {
		t.Error("the recording failed")
	}
	if _, err := os.Stat(ts.path(name)); errors.Is(err, os.ErrNotExist) {
		t.Error("the other file is gone")
	}
}
