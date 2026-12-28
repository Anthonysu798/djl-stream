package utils

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func TestRestoreAcceptsTrailingDataFromLegacyBackup(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE datastore (key TEXT); CREATE TABLE messages (id TEXT); CREATE TABLE restored (value TEXT); INSERT INTO restored VALUES ('ok');"); err != nil {
		t.Fatal(err)
	}

	backupFile := filepath.Join(t.TempDir(), "djl-stream-db.bak")
	Backup(db, backupFile)

	compressed, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatal(err)
	}
	compressed = append(compressed, []byte("trailing garbage from an older backup")...)
	if err := os.WriteFile(backupFile, compressed, 0o600); err != nil {
		t.Fatal(err)
	}

	databaseFile := filepath.Join(t.TempDir(), "djl-stream.db")
	if err := Restore(backupFile, databaseFile); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}

	restoredDB, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		t.Fatal(err)
	}
	defer restoredDB.Close()

	var value string
	if err := restoredDB.QueryRow("SELECT value FROM restored").Scan(&value); err != nil {
		t.Fatal(err)
	}
	if value != "ok" {
		t.Fatalf("restored value = %q, want %q", value, "ok")
	}
}

func TestBackupTruncatesExistingFile(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE datastore (key TEXT); CREATE TABLE messages (id TEXT); CREATE TABLE restored (value TEXT)"); err != nil {
		t.Fatal(err)
	}
	for i := range 512 {
		if _, err := db.Exec("INSERT INTO restored VALUES (?)", fmt.Sprintf("row-%08d-%08d", i, i*7919)); err != nil {
			t.Fatal(err)
		}
	}

	backupFile := filepath.Join(t.TempDir(), "djl-stream-db.bak")
	Backup(db, backupFile)
	if _, err := db.Exec("DELETE FROM restored"); err != nil {
		t.Fatal(err)
	}
	Backup(db, backupFile)
	secondBackup, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatal(err)
	}

	gzipReader, err := gzip.NewReader(bytes.NewReader(secondBackup))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, gzipReader); err != nil {
		t.Fatalf("new backup contains trailing data: %v", err)
	}
	if err := gzipReader.Close(); err != nil {
		t.Fatal(err)
	}

	databaseFile := filepath.Join(t.TempDir(), "restored.db")
	if err := Restore(backupFile, databaseFile); err != nil {
		t.Fatalf("round-trip Restore() error = %v", err)
	}

	restoredDB, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		t.Fatal(err)
	}
	defer restoredDB.Close()

	var count int
	if err := restoredDB.QueryRow("SELECT COUNT(*) FROM restored").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("round-trip row count = %d, want 0", count)
	}
}

// fileDatabase is set up like the one of the server.
func fileDatabase(t *testing.T, schema string) *sql.DB {
	t.Helper()
	// A name that means something in an address. Windows allows no question mark.
	name := "djl #1?100%.db"
	if runtime.GOOS == "windows" {
		name = "djl #1 100%.db"
	}
	db, err := sql.Open("sqlite3", databaseURL(filepath.Join(t.TempDir(), name), "cache=shared&_journal_mode=WAL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TABLE datastore (key TEXT); CREATE TABLE messages (id TEXT);" + schema); err != nil {
		t.Fatal(err)
	}
	return db
}

func noTemporaryFiles(t *testing.T, directory string) {
	t.Helper()
	if left, err := filepath.Glob(filepath.Join(directory, "*.tmp*")); err != nil || len(left) > 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

func TestBackupIsOfOneMoment(t *testing.T) {
	db := fileDatabase(t, `CREATE TABLE a_first (value INTEGER); CREATE TABLE middle (filler TEXT); CREATE TABLE z_last (value INTEGER);
		INSERT INTO a_first VALUES (0); INSERT INTO z_last VALUES (0);
		WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 5000) INSERT INTO middle SELECT hex(randomblob(50)) FROM n;`)

	stop, stopped := make(chan struct{}), make(chan int)
	go func() {
		written := 0
		for {
			select {
			case <-stop:
				stopped <- written
				return
			default:
			}
			if _, err := db.Exec("BEGIN; UPDATE a_first SET value = value + 1; UPDATE z_last SET value = value + 1; COMMIT;"); err != nil {
				t.Errorf("writing during a backup: %v", err)
				stopped <- written
				return
			}
			written++
			time.Sleep(time.Millisecond)
		}
	}()

	directory := t.TempDir()
	for i := range 3 {
		backupFile := filepath.Join(directory, fmt.Sprintf("%d.bak", i))
		if err := WriteBackup(db, backupFile); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(backupFile)
		if err != nil {
			t.Fatal(err)
		}
		// Windows has no such modes.
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Errorf("the backup has the mode %v", info.Mode())
		}
		restored := filepath.Join(t.TempDir(), "restored.db")
		if err := Restore(backupFile, restored); err != nil {
			t.Fatal(err)
		}
		copied, err := sql.Open("sqlite3", restored)
		if err != nil {
			t.Fatal(err)
		}
		var first, last, filler int
		err = copied.QueryRow("SELECT (SELECT value FROM a_first), (SELECT value FROM z_last), (SELECT count(*) FROM middle)").Scan(&first, &last, &filler)
		_ = copied.Close()
		if err != nil || first != last || filler != 5000 {
			t.Errorf("the backup has %d and %d, which were always equal, and %d rows, %v", first, last, filler, err)
		}
	}
	close(stop)
	if written := <-stopped; written == 0 {
		t.Error("nothing was written during the backups")
	}
	noTemporaryFiles(t, directory)
}

type fullDisk struct {
	to   io.Writer
	room int
}

func (d *fullDisk) Write(p []byte) (int, error) {
	if len(p) > d.room {
		return 0, syscall.ENOSPC
	}
	d.room -= len(p)
	return d.to.Write(p)
}

func TestFullDiskLeavesTheBackupBefore(t *testing.T) {
	db := fileDatabase(t, `CREATE TABLE filler (value TEXT);
		WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 2000) INSERT INTO filler SELECT hex(randomblob(50)) FROM n;`)
	backupFile := filepath.Join(t.TempDir(), "djl-stream-db.bak")
	if err := WriteBackup(db, backupFile); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { throughDisk = func(file *os.File) io.Writer { return file } })
	// Full at once, on the way, and for the very last bytes.
	for _, room := range []int{0, len(before) / 2, len(before) - 4} {
		throughDisk = func(file *os.File) io.Writer { return &fullDisk{to: file, room: room} }
		if err := WriteBackup(db, backupFile); !errors.Is(err, syscall.ENOSPC) {
			t.Errorf("with room for %d bytes: %v", room, err)
		}
		if after, err := os.ReadFile(backupFile); err != nil || !bytes.Equal(before, after) {
			t.Errorf("with room for %d bytes the backup before was changed, %v", room, err)
		}
		noTemporaryFiles(t, filepath.Dir(backupFile))
	}
}

func TestDatabaseURL(t *testing.T) {
	for file, want := range map[string]string{
		"/app/data/a.db":     "file:///app/data/a.db",
		"C:/Users/dj/a b.db": "file:///C:/Users/dj/a%20b.db",
		"/data/a?b#c%d.db":   "file:///data/a%3Fb%23c%25d.db",
	} {
		if got := databaseURL(file, ""); got != want {
			t.Errorf("%s became %s, want %s", file, got, want)
		}
	}
}
