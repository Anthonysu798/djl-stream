package transcoder

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

type fakeEngineConfig struct {
	models.EngineConfig
	ffmpegPath string
}

func (f fakeEngineConfig) GetFfMpegPath() string { return f.ffmpegPath }
func (f fakeEngineConfig) GetVideoCodec() string { return "libx264" }
func (f fakeEngineConfig) GetStreamLatencyLevel() models.LatencyLevel {
	return models.GetLatencyLevel(2)
}

func (f fakeEngineConfig) GetStreamOutputVariants() []models.StreamOutputVariant {
	return []models.StreamOutputVariant{{}}
}

// inEmptyDirectory runs the test in an empty directory without ffmpeg, and
// returns a file with the given content that counts as ffmpeg.
func inEmptyDirectory(t *testing.T, script string) (*config.Config, fakeEngineConfig) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for ffmpeg is a shell script")
	}
	directory := t.TempDir()
	t.Chdir(directory)
	t.Setenv("PATH", "")
	ffmpegPath := filepath.Join(directory, "fake-ffmpeg")
	if err := os.WriteFile(ffmpegPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return &config.Config{LogDirectory: directory, TempDir: directory, HLSDirectory: filepath.Join(config.DataDirectory, "hls")}, fakeEngineConfig{ffmpegPath: ffmpegPath}
}

func startAndGetError(t *testing.T, transcoder *Transcoder) error {
	t.Helper()
	completed := 0
	var result error
	transcoder.TranscoderCompleted = func(err error) {
		completed++
		result = err
	}
	transcoder.Start(true)
	if completed != 1 {
		t.Fatalf("completion was reported %d times, want once", completed)
	}
	return result
}

func TestStartReportsFfmpegThatCannotRun(t *testing.T) {
	cfg, engineConfig := inEmptyDirectory(t, "#!/nonexistent/interpreter\n")
	transcoder, err := NewTranscoder(cfg, engineConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := startAndGetError(t, transcoder); err == nil {
		t.Error("no error for an ffmpeg that can't run")
	}
}

func TestStartReportsUnusableVideoDirectory(t *testing.T) {
	cfg, engineConfig := inEmptyDirectory(t, "#!/bin/sh\n")
	// A file where the data directory should be.
	if err := os.WriteFile(config.DataDirectory, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	transcoder, err := NewTranscoder(cfg, engineConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := startAndGetError(t, transcoder); err == nil {
		t.Error("no error although the video has no place to go")
	}
}

func TestStopBeforeStart(t *testing.T) {
	cfg, engineConfig := inEmptyDirectory(t, "#!/bin/sh\n: > started\n")
	transcoder, err := NewTranscoder(cfg, engineConfig)
	if err != nil {
		t.Fatal(err)
	}
	transcoder.Stop()
	if err := startAndGetError(t, transcoder); err == nil {
		t.Error("a stopped transcoder started")
	}
	if _, err := os.Stat("started"); err == nil {
		t.Error("ffmpeg ran although the transcoder was stopped")
	}
}

func TestMissingFfmpegIsAnError(t *testing.T) {
	cfg, _ := inEmptyDirectory(t, "")
	if _, err := NewTranscoder(cfg, fakeEngineConfig{}); err == nil {
		t.Error("NewTranscoder succeeded without ffmpeg")
	}

	if err := os.MkdirAll("0", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("0/segment.ts", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := NewThumbnailGenerator(cfg, fakeEngineConfig{}).fireThumbnailGenerator(".", 0); err == nil {
		t.Error("generating a thumbnail succeeded without ffmpeg")
	}
}
