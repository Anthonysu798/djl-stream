package mp4

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var (
	created   = time.Date(2026, 12, 24, 19, 30, 5, 0, time.UTC)
	testVideo = Video{Config: []byte{1, 100, 0, 31, 0xff, 0xe1, 0, 1, 0x67, 1, 0, 1, 0x68}, Width: 1280, Height: 720}
	testAudio = Audio{Config: []byte{0x11, 0x90}, SampleRate: 48000, Channels: 2}
)

// testFragment has two seconds of video and audio, of which every sample can be
// recognized.
func testFragment(number byte) Fragment {
	var fragment Fragment
	for i := range byte(4) {
		fragment.Video = append(fragment.Video, Sample{
			Duration: 500, Offset: 40, Keyframe: i == 0, Data: bytes.Repeat([]byte{number<<4 | i}, int(i)+1),
		})
	}
	for i := range byte(2) {
		fragment.Audio = append(fragment.Audio, Sample{Duration: 48000, Data: []byte{0xa0 | number, i, i}})
	}
	return fragment
}

func newFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "test.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func write(t *testing.T, f file, audio *Audio, fragments int) *Writer {
	t.Helper()
	w, err := Create(f, Info{Title: "First title", Created: created, Order: 7}, testVideo, audio)
	if err != nil {
		t.Fatal(err)
	}
	for i := range fragments {
		fragment := testFragment(byte(i))
		if audio == nil {
			fragment.Audio = nil
		}
		if err := w.WriteFragment(fragment); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func details(t *testing.T, f *os.File) Details {
	t.Helper()
	d, err := ReadDetails(f)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func size(t *testing.T, f *os.File) int64 {
	t.Helper()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

// checkSamples reads the video back through the index of a finished file.
func checkSamples(t *testing.T, f *os.File, fragments int) {
	t.Helper()
	wrapper, err := readHeader(f, fileTypeSize)
	if err != nil {
		t.Fatal(err)
	}
	index, err := readHeader(f, wrapper.end)
	if err != nil {
		t.Fatal(err)
	}
	if index.end != size(t, f) {
		t.Errorf("the index ends at %d, the file at %d", index.end, size(t, f))
	}
	content, err := readContent(f, index, maxIndexSize)
	if err != nil {
		t.Fatal(err)
	}
	offsets, ok := find(content, "trak", "mdia", "minf", "stbl", "co64")
	if !ok || len(offsets) != 8+8*fragments {
		t.Fatalf("expected %d chunks, got a box of %d bytes", fragments, len(offsets))
	}
	for i := range fragments {
		var want []byte
		for _, sample := range testFragment(byte(i)).Video {
			want = append(want, sample.Data...)
		}
		got := make([]byte, len(want))
		offset := int64(0)
		for _, b := range offsets[8+8*i : 16+8*i] {
			offset = offset<<8 | int64(b)
		}
		if _, err := f.ReadAt(got, offset); err != nil || !bytes.Equal(got, want) {
			t.Errorf("chunk %d has %x, want %x (%v)", i, got, want, err)
		}
	}
}

func TestFinish(t *testing.T) {
	for _, audio := range []*Audio{&testAudio, nil} {
		f := newFile(t)
		w := write(t, f, audio, 3)
		if d := details(t, f); d.Finished || d.Order != 7 || d.Title != "First title" || !d.Created.Equal(created) {
			t.Errorf("while it grows: %+v", d)
		}
		if err := w.Finish("Last title"); err != nil {
			t.Fatal(err)
		}
		if d := details(t, f); !d.Finished || d.Order != 7 || d.Title != "Last title" || d.Duration != 6*time.Second || !d.Created.Equal(created) {
			t.Errorf("finished: %+v", d)
		}
		checkSamples(t, f, 3)
	}
}

func TestRepairKeepsCompleteFragments(t *testing.T) {
	whole := newFile(t)
	w := write(t, whole, &testAudio, 2)
	twoFragments := w.Size()
	if err := w.WriteFragment(testFragment(2)); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(whole.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Wherever the third fragment was cut off, the first two are there.
	for cut := twoFragments; cut < int64(len(content)); cut++ {
		f := newFile(t)
		if _, err := f.Write(content[:cut]); err != nil {
			t.Fatal(err)
		}
		if err := Repair(f, cut); err != nil {
			t.Fatalf("cut at %d: %v", cut, err)
		}
		if d := details(t, f); !d.Finished || d.Duration != 4*time.Second || d.Title != "First title" {
			t.Fatalf("cut at %d: %+v", cut, d)
		}
		checkSamples(t, f, 2)
		f.Close() // Not all of them open at once.
	}
}

func TestRepairAfterPowerLoss(t *testing.T) {
	// A file can have its full size without all of its content.
	f := newFile(t)
	w := write(t, f, &testAudio, 1)
	if _, err := f.WriteAt(make([]byte, 5000), w.Size()); err != nil {
		t.Fatal(err)
	}
	if err := Repair(f, size(t, f)); err != nil {
		t.Fatal(err)
	}
	if d := details(t, f); !d.Finished || d.Duration != 2*time.Second {
		t.Errorf("%+v", d)
	}
}

func TestRepairWhenTheEndWasInterrupted(t *testing.T) {
	// The index was written, but nothing points to it yet.
	f := newFile(t)
	w := write(t, f, &testAudio, 2)
	if err := w.Finish("Title"); err != nil {
		t.Fatal(err)
	}
	var b builder
	b.placeholder()
	if _, err := f.WriteAt(b.b, fileTypeSize); err != nil {
		t.Fatal(err)
	}
	if err := Repair(f, size(t, f)); err != nil {
		t.Fatal(err)
	}
	if d := details(t, f); !d.Finished || d.Duration != 4*time.Second {
		t.Errorf("%+v", d)
	}
	checkSamples(t, f, 2)
}

func TestRepairWithoutVideo(t *testing.T) {
	whole := newFile(t)
	w := write(t, whole, &testAudio, 0)
	content, err := os.ReadFile(whole.Name())
	if err != nil {
		t.Fatal(err)
	}
	for cut := int64(0); cut <= w.Size(); cut++ {
		f := newFile(t)
		if _, err := f.Write(content[:cut]); err != nil {
			t.Fatal(err)
		}
		// Only the whole start says that it is ours. An empty file can go in any
		// case.
		want := ErrNotOurs
		if cut == w.Size() || cut == 0 {
			want = ErrNoVideo
		}
		if err := Repair(f, cut); !errors.Is(err, want) {
			t.Fatalf("cut at %d: %v, want %v", cut, err, want)
		}
		f.Close() // Not all of them open at once.
	}
}

func TestRepairLeavesWhatItCantRead(t *testing.T) {
	finished := newFile(t)
	if err := write(t, finished, &testAudio, 2).Finish("Title"); err != nil {
		t.Fatal(err)
	}
	damaged := newFile(t)
	if _, err := damaged.WriteAt(make([]byte, 2*smallFile), write(t, damaged, &testAudio, 0).Size()); err != nil {
		t.Fatal(err)
	}
	for _, f := range []*os.File{finished, damaged} {
		before, _ := os.ReadFile(f.Name())
		if len(before) < smallFile {
			// A small one is given up, but not touched.
			if err := Repair(f, size(t, f)); err == nil {
				t.Error("expected an error")
			}
		} else if err := Repair(f, size(t, f)); err == nil || errors.Is(err, ErrNoVideo) {
			t.Errorf("a file with content must not count as empty: %v", err)
		}
		if after, _ := os.ReadFile(f.Name()); !bytes.Equal(before, after) {
			t.Error("the file was changed")
		}
	}
}

func FuzzRepair(f *testing.F) {
	path := filepath.Join(f.TempDir(), "seed.mp4")
	seed, err := os.Create(path)
	if err != nil {
		f.Fatal(err)
	}
	w, _ := Create(seed, Info{Title: "Title", Created: created, Order: 7}, testVideo, &testAudio)
	_ = w.WriteFragment(testFragment(0))
	seed.Close()
	content, _ := os.ReadFile(path)
	f.Add(content)
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, content []byte) {
		file := newFile(t)
		if _, err := file.Write(content); err != nil {
			t.Fatal(err)
		}
		_, _ = ReadDetails(file)
		if Repair(file, int64(len(content))) == nil {
			if _, err := ReadDetails(file); err != nil {
				t.Errorf("a repaired file can't be read: %v", err)
			}
		}
	})
}

// fullDisk fails after a number of bytes, like a disk without space.
type fullDisk struct {
	*os.File
	space int64
}

func (d *fullDisk) WriteAt(b []byte, offset int64) (int, error) {
	if room := d.space - offset; int64(len(b)) > room {
		n, _ := d.File.WriteAt(b[:max(0, room)], offset)
		return n, errors.New("no space left on device")
	}
	return d.File.WriteAt(b, offset)
}

func TestFullDisk(t *testing.T) {
	f := newFile(t)
	disk := &fullDisk{File: f, space: 1 << 20}
	w := write(t, disk, &testAudio, 2)
	good := w.Size()

	disk.space = good + 30
	if err := w.WriteFragment(testFragment(2)); err == nil {
		t.Fatal("expected an error")
	}
	if err := w.Finish("Title"); err == nil {
		t.Fatal("expected an error")
	}
	if got := size(t, f); got != good {
		t.Errorf("the file has %d bytes instead of the %d that are complete", got, good)
	}
	if d := details(t, f); d.Finished {
		t.Error("the file claims to be finished")
	}

	disk.space = 1 << 20
	if err := w.Finish("Title"); err != nil {
		t.Fatal(err)
	}
	checkSamples(t, f, 2)
}
