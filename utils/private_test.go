package utils

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestKeepPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such modes")
	}
	root := t.TempDir()
	add := func(name string, mode os.FileMode) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		// Whatever the umask is.
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(want map[string]os.FileMode) {
		t.Helper()
		for name, mode := range want {
			info, err := os.Stat(filepath.Join(root, name))
			if err != nil || info.Mode().Perm() != mode {
				t.Errorf("%s has %v, %v, want %v", name, info.Mode().Perm(), err, mode)
			}
		}
	}

	for _, name := range []string{
		"data/djl-stream.db", "data/djl-stream.db-wal", "data/djl-stream.db.before-restore-1", "data/logo.png",
		"data/backup/djl-stream-db.bak", "data/backup/before-upgrade/djl-stream.db",
		"shared/djl-stream-db.bak", "shared/other.bak", "shared/theirs/djl-stream.txt", "elsewhere/site.db", "elsewhere/notes",
	} {
		add(name, 0o644)
	}
	add("data/djl-stream.db-shm", 0o400)
	data := filepath.Join(root, "data")

	KeepPrivate(data, filepath.Join(data, "djl-stream.db"), filepath.Join(data, "backup"))
	expect(map[string]os.FileMode{
		"data": 0o700, "data/djl-stream.db": 0o600, "data/djl-stream.db-wal": 0o600, "data/djl-stream.db-shm": 0o400,
		"data/djl-stream.db.before-restore-1": 0o600, "data/logo.png": 0o644,
		"data/backup": 0o700, "data/backup/djl-stream-db.bak": 0o600,
		"data/backup/before-upgrade": 0o700, "data/backup/before-upgrade/djl-stream.db": 0o600,
	})

	// Directories that others can use too stay as they are.
	KeepPrivate(data, filepath.Join(root, "elsewhere", "site.db"), filepath.Join(root, "shared"))
	expect(map[string]os.FileMode{
		"elsewhere": 0o755, "elsewhere/site.db": 0o600, "elsewhere/notes": 0o644,
		"shared": 0o755, "shared/djl-stream-db.bak": 0o600, "shared/other.bak": 0o644, "shared/theirs": 0o755, "shared/theirs/djl-stream.txt": 0o644,
	})

	// Nothing there yet is no problem.
	KeepPrivate(filepath.Join(root, "new"), filepath.Join(root, "new", "a.db"), filepath.Join(root, "new", "backup"))
}
