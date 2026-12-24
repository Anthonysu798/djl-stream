package recordings

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nareix/joy5/av"

	"github.com/Anthonysu798/djl-stream/models"
)

const wrongLabel = 1 << 63

// source plays a broadcaster: 25 pictures a second with a keyframe every second,
// and sound. Everything is optional.
type source struct {
	length time.Duration
	// clock is what the label of a packet says, in milliseconds.
	clock func(kind int, happened time.Duration) int64
	// isSilent leaves packets out.
	isSilent func(kind int, happened time.Duration) bool
	// wrong is by how much a single label is off.
	wrong func(kind, number int, happened time.Duration) int64
	// delay is how long the network takes.
	delay func(happened time.Duration) time.Duration
}

func milliseconds(d time.Duration) int64 { return d.Milliseconds() }

// send sends all of it. The content of each packet is its right label, and a mark
// when it was sent with a wrong one.
func (s source) send(ts *testService, receive func(av.Packet)) {
	begin := time.Date(2026, 12, 24, 19, 30, 5, 0, time.Local)
	var arrived atomic.Int64
	ts.now = func() time.Time { return begin.Add(time.Duration(arrived.Load())) }

	numbers := map[int]int{}
	latest := time.Duration(0)
	send := func(kind int, isKeyframe bool, happened time.Duration) {
		numbers[kind]++
		if s.isSilent != nil && s.isSilent(kind, happened) {
			return
		}
		label := 3_600_000 + milliseconds(happened)
		if s.clock != nil {
			label = s.clock(kind, happened)
		}
		content, sent := uint64(label), label //nolint:gosec
		if s.wrong != nil {
			if off := s.wrong(kind, numbers[kind], happened); off != 0 {
				content |= wrongLabel
				sent += off
			}
		}
		// Packets can't overtake each other.
		at := happened
		if s.delay != nil {
			at += s.delay(happened)
		}
		latest = max(latest, at)
		arrived.Store(int64(latest))
		receive(av.Packet{
			Type: kind, IsKeyFrame: isKeyframe,
			Time: time.Duration(uint32(sent)) * time.Millisecond,                                               //nolint:gosec // The protocol has 32 bits.
			Data: binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64(nil, content), uint64(happened)), //nolint:gosec
		})
		ts.waitForRoom()
	}
	const sound = 1024 * time.Second / 48000
	next := time.Duration(0)
	for i := time.Duration(0); i*40*time.Millisecond < s.length; i++ {
		happened := i * 40 * time.Millisecond
		send(av.H264, i%25 == 0, happened)
		for ; next < happened+40*time.Millisecond; next += sound {
			send(av.AAC, false, next)
		}
	}
}

func (ts *testService) waitForRoom() {
	ts.mu.Lock()
	queue := ts.show.queue
	ts.mu.Unlock()
	for {
		queue.mu.Lock()
		bytes := queue.bytes
		queue.mu.Unlock()
		if bytes < queueLimit/2 {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

// record records all of it, and returns the files in the order in which they were
// made.
func (s source) record(t *testing.T) (*testService, []Recording, []fileContent) {
	t.Helper()
	ts := newTestService(t)
	s.send(ts, ts.connectWithSound())
	ts.End()
	recordings := ts.wait()
	slices.Reverse(recordings)
	var contents []fileContent
	for _, recording := range recordings {
		contents = append(contents, readFragments(t, ts.path(recording.ID)))
	}
	return ts, recordings, contents
}

// offsets returns the least and the most that packets with a right label are away
// from it. The file is in sync if and only if that is the same for all of them.
func offsets(track []placed) (least, most int64, right int) {
	for _, p := range track {
		if uint64(p.happened)&wrongLabel != 0 { //nolint:gosec
			continue
		}
		off := milliseconds(p.at) - int64(p.happened)
		if right == 0 {
			least, most = off, off
		}
		least, most = min(least, off), max(most, off)
		right++
	}
	return least, most, right
}

// hasTwoClocks reports whether the labels of the tracks are too far apart to be
// from one clock. Then the sound is where it arrived, and checked for that.
func (c fileContent) hasTwoClocks(t *testing.T, delay time.Duration) bool {
	t.Helper()
	picture, _, _ := offsets(c.video)
	sound, _, n := offsets(c.audio)
	if n == 0 || (picture-sound < 10_000 && sound-picture < 10_000) {
		return false
	}
	off := (c.audio[0].at - c.audio[0].extra) - (c.video[0].at - c.video[0].extra)
	if off.Abs() > delay+100*time.Millisecond {
		t.Errorf("sound with a clock of its own is off by %s", off)
	}
	return true
}

// checkLabels compares a file with nothing but the labels of the source.
func checkLabels(t *testing.T, content fileContent) {
	t.Helper()
	leastPicture, mostPicture, _ := offsets(content.video)
	// The first sound has none before it to tell whether it or the second one is
	// wrong.
	leastSound, mostSound, sounds := offsets(content.audio[min(1, len(content.audio)):])
	// Next to a wrong label, a right one can be taken for it while the network
	// catches up. That moves one picture by less than its length. And a clock
	// that goes back by next to nothing is squeezed in.
	moved, usual := 0, leastPicture
	for _, p := range content.video[len(content.video)/2:] {
		if uint64(p.happened)&wrongLabel == 0 { //nolint:gosec
			usual = milliseconds(p.at) - int64(p.happened)
			break
		}
	}
	wrong := 0
	for _, p := range content.video {
		if uint64(p.happened)&wrongLabel != 0 { //nolint:gosec
			wrong++
		} else if off := milliseconds(p.at) - int64(p.happened); off != usual { //nolint:gosec
			moved++
		}
	}
	if mostPicture-leastPicture > squeeze || moved > wrong+4 {
		t.Errorf("the pictures are between %d and %d ms from their labels", leastPicture, mostPicture)
	}
	if sounds > 0 && (mostSound-usual > 52 || usual-leastSound > 52) {
		t.Errorf("the sound is between %d and %d ms from its labels, the pictures %d", leastSound, mostSound, usual)
	}
	for name, track := range map[string][]placed{"pictures": content.video, "sounds": content.audio} {
		// A wrong label puts its packet between its neighbors.
		for i := 1; i+1 < len(track); i++ {
			if uint64(track[i].happened)&wrongLabel == 0 { //nolint:gosec
				continue
			}
			if track[i+1].at-track[i-1].at > time.Second {
				continue // Anywhere in a pause is between them.
			}
			if off := track[i].at - track[i-1].at; off < 0 || off > 100*time.Millisecond {
				t.Errorf("a packet with a wrong label among the %s is %s after the one before", name, off)
			}
		}
	}
}

// checkOneFile expects that everything is in one file, as long as the labels say.
func (s source) checkOneFile(t *testing.T, length time.Duration) fileContent {
	t.Helper()
	_, recordings, contents := s.record(t)
	if len(recordings) != 1 {
		t.Fatalf("expected one file, got %+v", recordings)
	}
	if d := recordings[0].Duration; (d - length).Abs() > 100*time.Millisecond {
		t.Errorf("%s became %s", length, d)
	}
	checkLabels(t, contents[0])

	pictures, sounds := 0, 0
	for happened := time.Duration(0); happened < s.length; happened += 40 * time.Millisecond {
		if s.isSilent == nil || !s.isSilent(av.H264, happened) {
			pictures++
		}
	}
	for happened := time.Duration(0); happened < s.length; happened += 1024 * time.Second / 48000 {
		if s.isSilent == nil || !s.isSilent(av.AAC, happened) {
			sounds++
		}
	}
	if len(contents[0].video) != pictures || len(contents[0].audio) < sounds-2 {
		t.Errorf("%d of %d pictures and %d of %d sounds are there", len(contents[0].video), pictures, len(contents[0].audio), sounds)
	}
	return contents[0]
}

func TestPausesStayPauses(t *testing.T) {
	const begin = 5 * time.Second
	never := [2]time.Duration{-1, -1}
	type pauses map[int][2]time.Duration
	cases := map[string]pauses{}
	for _, long := range []time.Duration{3 * time.Second, 9500 * time.Millisecond, 11 * time.Second, 15 * time.Second, 30 * time.Second, 10 * time.Minute} {
		pause := [2]time.Duration{begin, begin + long}
		cases[fmt.Sprintf("picture %s", long)] = pauses{av.H264: pause, av.AAC: never}
		cases[fmt.Sprintf("sound %s", long)] = pauses{av.H264: never, av.AAC: pause}
		cases[fmt.Sprintf("both %s", long)] = pauses{av.H264: pause, av.AAC: pause}
		for _, later := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 3 * time.Second, 5 * time.Second} {
			shifted := [2]time.Duration{begin + later, begin + later + long}
			cases[fmt.Sprintf("both %s, sound %s later", long, later)] = pauses{av.H264: pause, av.AAC: shifted}
			cases[fmt.Sprintf("both %s, picture %s later", long, later)] = pauses{av.H264: shifted, av.AAC: pause}
		}
	}
	for name, pause := range cases {
		t.Run(name, func(t *testing.T) {
			length := max(pause[av.H264][1], pause[av.AAC][1]) + 5*time.Second
			source{length: length, isSilent: func(kind int, happened time.Duration) bool {
				return happened >= pause[kind][0] && happened < pause[kind][1]
			}}.checkOneFile(t, length)
		})
	}
}

func TestWrongLabels(t *testing.T) {
	for _, size := range []int64{120, 200, 500, 1000, 3000} {
		for _, off := range []int64{size, -size} {
			for _, kind := range []int{av.H264, av.AAC} {
				for _, every := range []int{0, 50, 7} {
					t.Run(fmt.Sprintf("%s %d ms, one in %d", av.PacketTypeString[kind], off, every), func(t *testing.T) {
						source{length: 40 * time.Second, wrong: func(k, number int, happened time.Duration) int64 {
							isWrong := number == 200
							if every > 0 {
								isWrong = number%every == 0
							}
							if k == kind && isWrong && happened < 39*time.Second {
								return off
							}
							return 0
						}}.checkOneFile(t, 40*time.Second)
					})
				}
			}
		}
	}
}

func TestTwoClocks(t *testing.T) {
	for _, by := range []int64{11_000, -11_000, 60_000, -60_000} {
		s := source{length: 12 * time.Second, clock: func(kind int, happened time.Duration) int64 {
			if kind == av.AAC {
				return 7_200_000 + by + milliseconds(happened)
			}
			return 7_200_000 + milliseconds(happened)
		}}
		_, recordings, contents := s.record(t)
		if len(recordings) != 1 || !isAbout(recordings[0].Duration, 12) {
			t.Fatalf("%d ms apart: %+v", by, recordings)
		}
		picture, _, _ := offsets(contents[0].video)
		least, most, _ := offsets(contents[0].audio)
		if d := least + by - picture; d > 60 || d < -60 || most-least > 52 {
			t.Errorf("%d ms apart: the sound is off by %d ms", by, d)
		}
	}
}

func TestDelayThatIsMeant(t *testing.T) {
	// Labels that are a few seconds apart are one clock.
	for _, by := range []int64{2000, -2000, 9000} {
		s := source{length: 15 * time.Second, clock: func(kind int, happened time.Duration) int64 {
			if kind == av.AAC {
				return 7_200_000 + by + milliseconds(happened)
			}
			return 7_200_000 + milliseconds(happened)
		}}
		_, recordings, contents := s.record(t)
		if len(recordings) != 1 {
			t.Fatalf("%+v", recordings)
		}
		checkLabels(t, contents[0])
	}
}

func TestSoundThatStartsLate(t *testing.T) {
	for _, late := range []time.Duration{2 * time.Second, 11 * time.Second, 30 * time.Second, 10 * time.Minute} {
		source{length: late + 10*time.Second, isSilent: func(kind int, happened time.Duration) bool {
			return kind == av.AAC && happened < late
		}}.checkOneFile(t, late+10*time.Second)
	}
}

func TestLabelsStartAgainAt32Bits(t *testing.T) {
	source{length: 12 * time.Second, clock: func(_ int, happened time.Duration) int64 {
		return 1<<32 - 5000 + milliseconds(happened)
	}}.checkOneFile(t, 12*time.Second)
}

func TestSlowNetwork(t *testing.T) {
	// Nothing for nine seconds, and then everything at once.
	source{length: 40 * time.Second, delay: func(happened time.Duration) time.Duration {
		if happened > 10*time.Second && happened < 19*time.Second {
			return 19*time.Second - happened
		}
		return 0
	}, isSilent: func(kind int, happened time.Duration) bool {
		return kind == av.H264 && happened > 10500*time.Millisecond && happened < 18500*time.Millisecond
	}}.checkOneFile(t, 40*time.Second)
}

// A clock that breaks ends the file. The next one is in sync again.
func TestBrokenClockStartsANewPart(t *testing.T) {
	const at = 5 * time.Second
	for name, test := range map[string]struct {
		picture, sound int64
	}{
		"both back":             {-3000, -3000},
		"both back a little":    {-500, -500},
		"both back a lot":       {-3_500_000, -3_500_000},
		"both far ahead":        {60_000, 60_000},
		"both ahead":            {20_000, 20_000},
		"only the picture back": {-3000, 0},
		"only the sound back":   {0, -3000},
	} {
		for _, later := range []time.Duration{0, 60 * time.Millisecond, -60 * time.Millisecond} {
			t.Run(fmt.Sprintf("%s, sound %s later", name, later), func(t *testing.T) {
				_, recordings, contents := source{length: 15 * time.Second, clock: func(kind int, happened time.Duration) int64 {
					label := 3_600_000 + milliseconds(happened)
					if kind == av.H264 && happened >= at {
						label += test.picture
					} else if kind == av.AAC && happened >= at+later {
						label += test.sound
					}
					return label
				}}.record(t)
				if len(recordings) != 2 || recordings[1].Part != 2 {
					t.Fatalf("expected two parts, got %+v", recordings)
				}
				total := time.Duration(0)
				for i, content := range contents {
					checkLabels(t, content)
					total += recordings[i].Duration
				}
				// The new part begins with the next keyframe.
				if total < 12*time.Second || total > 18200*time.Millisecond {
					t.Errorf("15 seconds became %s", total)
				}
			})
		}
	}
}

func TestClockThatBreaksAllTheTime(t *testing.T) {
	ts, recordings, contents := source{length: 5 * time.Minute, clock: func(_ int, happened time.Duration) int64 {
		return 36_000_000 + milliseconds(happened) - 2000*int64(happened/(3*time.Second))
	}}.record(t)
	if len(recordings) < 2 || len(recordings) > 20 {
		t.Errorf("there are %d parts", len(recordings))
	}
	for _, content := range contents {
		checkLabels(t, content)
	}
	ts.settings.enabled = true
	if !hasWarning(ts, models.WarningRecordingFailed) {
		t.Error("expected a warning")
	}
	// The next stream has another chance.
	source{length: 5 * time.Second}.send(ts, ts.connectWithSound())
	ts.End()
	if again := ts.wait(); len(again) != len(recordings)+1 {
		t.Errorf("the next stream was not recorded: %d", len(again)-len(recordings))
	}
}

// Everything at once, compared with nothing but the labels.
func TestRandomSources(t *testing.T) {
	twoClocks := 0
	// The last ones found mistakes.
	seeds := []uint64{1355, 2872}
	for seed := range uint64(randomSources) {
		seeds = append(seeds, seed)
	}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 3)) //nolint:gosec
		between := func(from, to time.Duration) time.Duration {
			return from + time.Duration(random.Int64N(int64(to-from)))
		}
		const length = 90 * time.Second

		var breaks []time.Duration
		var sizes []int64
		for at := between(5*time.Second, 60*time.Second); at < 80*time.Second; at += between(5*time.Second, 40*time.Second) {
			breaks = append(breaks, at)
			size := milliseconds(between(-30*time.Second, 30*time.Second))
			if size > -200 && size < 0 {
				size = -200 // Less is squeezed in, see squeeze.
			}
			sizes = append(sizes, size)
		}
		skew := between(-80*time.Millisecond, 80*time.Millisecond)
		pauses := map[int][][2]time.Duration{}
		for range random.IntN(4) {
			kind, from := []int{av.H264, av.AAC}[random.IntN(2)], between(3*time.Second, 70*time.Second)
			pauses[kind] = append(pauses[kind], [2]time.Duration{from, from + between(500*time.Millisecond, 25*time.Second)})
		}
		oddOnes, stall := random.IntN(3)*2, between(0, 80*time.Second)
		wrong := map[[2]int]int64{}
		for number := 100; number < 4000; number += 10 {
			for _, kind := range []int{av.H264, av.AAC} {
				if random.IntN(100) < oddOnes {
					wrong[[2]int{kind, number}] = milliseconds(between(-3*time.Second, 3*time.Second))
				}
			}
		}

		_, recordings, contents := source{
			length: length,
			clock: func(kind int, happened time.Duration) int64 {
				label := 36_000_000 + milliseconds(happened)
				for i, at := range breaks {
					if (kind == av.H264 && happened >= at) || (kind == av.AAC && happened >= at+skew) {
						label += sizes[i]
					}
				}
				return label
			},
			isSilent: func(kind int, happened time.Duration) bool {
				return slices.ContainsFunc(pauses[kind], func(pause [2]time.Duration) bool {
					return happened >= pause[0] && happened < pause[1]
				})
			},
			wrong: func(kind, number int, happened time.Duration) int64 {
				// Right at a break, a wrong label can look like the right one.
				if slices.ContainsFunc(breaks, func(at time.Duration) bool { return (happened - at).Abs() < 300*time.Millisecond }) {
					return 0
				}
				return wrong[[2]int{kind, number}]
			},
			delay: func(happened time.Duration) time.Duration {
				if happened >= stall && happened < stall+8*time.Second {
					return stall + 8*time.Second - happened
				}
				return 0
			},
		}.record(t)
		for _, content := range contents {
			if content.hasTwoClocks(t, 8*time.Second) {
				twoClocks++
			} else {
				checkLabels(t, content)
			}
		}
		if len(recordings) == 0 || len(recordings) > 2*len(breaks)+1 {
			t.Errorf("%d breaks made %d files", len(breaks), len(recordings))
		}
		if t.Failed() {
			t.Fatalf("seed %d: breaks at %v by %v ms, sound %s later, pauses %v, stall at %s, %d wrong labels", seed, breaks, sizes, skew, pauses, stall, len(wrong))
		}
	}
	// It happens when the clock breaks while one track has not begun yet.
	if twoClocks > randomSources/20 {
		t.Errorf("%d files seem to have two clocks", twoClocks)
	}
}

const randomSources = 150

func TestTwoHours(t *testing.T) {
	const length = 2 * time.Hour
	source{
		length: length,
		clock: func(kind int, happened time.Duration) int64 {
			// The label starts again at 32 bits after an hour.
			return 1<<32 - 3_600_000 + milliseconds(happened)
		},
		isSilent: func(kind int, happened time.Duration) bool {
			minute := happened % (7 * time.Minute)
			return (kind == av.AAC && minute > 2*time.Minute && minute < 3*time.Minute) ||
				(kind == av.H264 && minute > 5*time.Minute && minute < 5*time.Minute+20*time.Second)
		},
		wrong: func(_, number int, _ time.Duration) int64 {
			if number%5000 == 0 {
				return 1500 - 3000*int64(number/5000%2)
			}
			return 0
		},
	}.checkOneFile(t, length)
}
