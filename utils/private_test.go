package utils

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// tree is a directory with files whose mode is as given, whatever the umask is.
type tree struct {
	*testing.T
	root string
}

func newTree(t *testing.T, names ...string) tree {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such modes")
	}
	tr := tree{T: t, root: t.TempDir()}
	for _, name := range names {
		if err := os.MkdirAll(filepath.Dir(tr.path(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tr.path(name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		tr.setMode(name, 0o644)
	}
	return tr
}

func (tr tree) path(name string) string { return filepath.Join(tr.root, name) }

func (tr tree) setMode(name string, mode os.FileMode) {
	tr.Helper()
	if err := os.Chmod(tr.path(name), mode); err != nil {
		tr.Fatal(err)
	}
}

func (tr tree) link(target, name string) {
	tr.Helper()
	if err := os.Symlink(tr.path(target), tr.path(name)); err != nil {
		tr.Fatal(err)
	}
}

func (tr tree) protect(database, backups string) error {
	return PrivateFiles{
		DataDirectory: tr.path("data"), Database: tr.path(database), Backups: tr.path(backups),
		BackupNames: []string{"djl-stream", "oldname"},
	}.protect()
}

func (tr tree) expect(want map[string]os.FileMode) {
	tr.Helper()
	for name, mode := range want {
		info, err := os.Stat(tr.path(name))
		if err != nil {
			tr.Error(err)
		} else if info.Mode().Perm() != mode {
			tr.Errorf("%s has %v, want %v", name, info.Mode().Perm(), mode)
		}
	}
}

func TestDatabaseIsKeptPrivate(t *testing.T) {
	tr := newTree(t, "data/djl-stream.db", "data/djl-stream.db-wal", "data/djl-stream.db-shm", "data/djl-stream.db.before-restore-1",
		"data/logo.png", "data/backup/djl-stream-db.bak", "data/backup/before-upgrade/djl-stream.db")
	tr.setMode("data/djl-stream.db-shm", 0o400)
	if err := tr.protect("data/djl-stream.db", "data/backup"); err != nil {
		t.Error(err)
	}
	tr.expect(map[string]os.FileMode{
		"data": 0o700, "data/djl-stream.db": 0o600, "data/djl-stream.db-wal": 0o600, "data/djl-stream.db-shm": 0o400,
		"data/djl-stream.db.before-restore-1": 0o600, "data/logo.png": 0o644,
		"data/backup": 0o700, "data/backup/djl-stream-db.bak": 0o600,
		"data/backup/before-upgrade": 0o700, "data/backup/before-upgrade/djl-stream.db": 0o600,
	})

	// Nothing there yet is no problem.
	if err := newTree(t).protect("data/djl-stream.db", "data/backup"); err != nil {
		t.Errorf("on a new server: %v", err)
	}
}

func TestSharedDirectoriesStayOpen(t *testing.T) {
	tr := newTree(t, "data/logo.png", "elsewhere/site.db", "elsewhere/notes",
		"shared/djl-stream-db.bak", "shared/oldnamedb.bak", "shared/oldname-v8.bak", "shared/other.bak", "shared/djl-stream.txt", "shared/theirs/djl-stream-db.bak")
	if err := tr.protect("elsewhere/site.db", "shared"); err != nil {
		t.Error(err)
	}
	tr.expect(map[string]os.FileMode{
		"elsewhere": 0o755, "elsewhere/site.db": 0o600, "elsewhere/notes": 0o644,
		"shared": 0o755, "shared/djl-stream-db.bak": 0o600, "shared/oldnamedb.bak": 0o600, "shared/oldname-v8.bak": 0o600,
		"shared/other.bak": 0o644, "shared/djl-stream.txt": 0o644, "shared/theirs": 0o755, "shared/theirs/djl-stream-db.bak": 0o644,
	})
}

func TestOnlyChosenLinksAreFollowed(t *testing.T) {
	tr := newTree(t, "data/logo.png", "disk/djl-stream.db", "disk/djl-stream.db-wal", "nas/djl-stream-db.bak", "nas/photo.jpg", "private/key", "private/folder/key")
	tr.link("disk/djl-stream.db", "data/djl-stream.db")
	tr.link("nas", "data/backup")
	// Somebody else put these there.
	tr.link("private/key", "disk/djl-stream.db.key")
	tr.link("private/key", "nas/djl-stream-key.bak")
	tr.link("private/folder", "nas/djl-stream-folder.bak")
	if err := tr.protect("data/djl-stream.db", "data/backup"); err != nil {
		t.Error(err)
	}
	tr.expect(map[string]os.FileMode{
		"data": 0o700, "disk": 0o755, "disk/djl-stream.db": 0o600, "disk/djl-stream.db-wal": 0o600,
		// The directory that the link leads to is not only for the server.
		"nas": 0o755, "nas/djl-stream-db.bak": 0o600, "nas/photo.jpg": 0o644,
		"private/key": 0o644, "private/folder": 0o755, "private/folder/key": 0o644,
	})
	// Also when it became a link after it was found.
	if err := closeToOthers(tr.path("disk/djl-stream.db.key")); err == nil {
		t.Error("a link was opened")
	}
	tr.expect(map[string]os.FileMode{"private/key": 0o644})
}

func TestWhatCannotBeProtectedIsReported(t *testing.T) {
	tr := newTree(t, "data/djl-stream.db", "data/backup/closed/djl-stream-db.bak", "data/backup/djl-stream-db.bak")
	if os.Geteuid() == 0 {
		t.Skip("root can do everything")
	}
	tr.setMode("data/backup/closed", 0o055)
	t.Cleanup(func() { tr.setMode("data/backup/closed", 0o700) })
	if err := tr.protect("data/djl-stream.db", "data/backup"); err == nil {
		t.Error("nothing was reported")
	}
	// The rest is done all the same.
	tr.expect(map[string]os.FileMode{"data/djl-stream.db": 0o600, "data/backup/djl-stream-db.bak": 0o600})
}
