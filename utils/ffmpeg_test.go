package utils

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A missing ffmpeg must be an error that the caller can handle, and must be
// noticed as fixed on the next call.
func TestValidatedFfmpegPathReportsMissingBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("executable permissions work differently on Windows")
	}

	directory := t.TempDir()
	t.Chdir(directory)
	t.Setenv("PATH", directory)

	configuredPath := filepath.Join(t.TempDir(), "my-ffmpeg")
	for _, path := range []string{"", configuredPath} {
		if got, err := ValidatedFfmpegPath(path); err == nil {
			t.Errorf("ValidatedFfmpegPath(%q) = %q, want an error", path, got)
		}
	}

	if err := os.WriteFile(configuredPath, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := ValidatedFfmpegPath(configuredPath)
	if err != nil || got != configuredPath {
		t.Errorf("ValidatedFfmpegPath(%q) = %q, %v", configuredPath, got, err)
	}
}

func TestCleanupDirectoryReportsErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CleanupDirectory(file); err == nil {
		t.Error("cleaning up a file as if it were a directory reported success")
	}
}
