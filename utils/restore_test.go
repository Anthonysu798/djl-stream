package utils

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// createTestDatabase writes a database in the state a killed server leaves
// behind: the value "latest" is only in the -wal file.
func createTestDatabase(t *testing.T, databaseFile string) {
	t.Helper()

	source := filepath.Join(t.TempDir(), "source.db")
	db, err := sql.Open("sqlite3", source+"?_journal_mode=WAL")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, statement := range []string{
		"CREATE TABLE datastore (value TEXT)",
		"CREATE TABLE messages (id TEXT)",
		"INSERT INTO datastore VALUES ('checkpointed')",
		"PRAGMA wal_checkpoint(TRUNCATE)",
		"UPDATE datastore SET value = 'latest'",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	// Closing the database would empty the -wal file, so copy it while open.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := Copy(source+suffix, databaseFile+suffix); err != nil {
			t.Fatal(err)
		}
	}
}

func readTestValue(t *testing.T, databaseFile string) string {
	t.Helper()
	db, err := sql.Open("sqlite3", databaseFile+"?_journal_mode=WAL")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var value string
	if err := db.QueryRow("SELECT value FROM datastore").Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func gzipped(t *testing.T, content string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const testDump = `BEGIN TRANSACTION;
CREATE TABLE datastore (value TEXT);
INSERT INTO datastore VALUES ('restored');
CREATE TABLE messages (id TEXT);
COMMIT;`

func readDirectory(t *testing.T, directory string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string]string)
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(content)
	}
	return files
}

func TestRestoreRejectsBadBackups(t *testing.T) {
	good := gzipped(t, testDump)
	corrupt := bytes.Clone(good)
	corrupt[len(corrupt)/2] ^= 0xff

	for name, backup := range map[string][]byte{
		"missing":                 nil,
		"empty":                   {},
		"truncated":               good[:len(good)/2],
		"corrupt":                 corrupt,
		"nothing inside":          gzipped(t, ""),
		"not a database":          gzipped(t, "hello"),
		"cut off in a statement":  gzipped(t, testDump[:90]),
		"cut off between two":     gzipped(t, testDump[:len(testDump)-len("COMMIT;")]),
		"another program's":       gzipped(t, "CREATE TABLE other (value TEXT);"),
		"fails after some tables": gzipped(t, "CREATE TABLE datastore (value TEXT); INSERT INTO nowhere VALUES (1);"),
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			databaseFile := filepath.Join(directory, "test.db")
			createTestDatabase(t, databaseFile)
			before := readDirectory(t, directory)

			backupFile := filepath.Join(t.TempDir(), "test.bak")
			if backup != nil {
				if err := os.WriteFile(backupFile, backup, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			if err := Restore(backupFile, databaseFile); err == nil {
				t.Error("Restore accepted the backup")
			}

			after := readDirectory(t, directory)
			for file, content := range before {
				if after[file] != content {
					t.Errorf("%s was changed", file)
				}
				delete(after, file)
			}
			for file := range after {
				t.Errorf("%s was left behind", file)
			}
			if t.Failed() {
				return
			}
			if value := readTestValue(t, databaseFile); value != "latest" {
				t.Errorf("value = %q, want latest", value)
			}
		})
	}
}

func TestRestoreReplacesDatabaseAndKeepsTheOld(t *testing.T) {
	directory := t.TempDir()
	databaseFile := filepath.Join(directory, "test.db")
	createTestDatabase(t, databaseFile)

	// Files of a restore that was interrupted.
	for _, suffix := range []string{".restoring", ".restoring-journal"} {
		if err := os.WriteFile(databaseFile+suffix, []byte("junk"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	backupFile := filepath.Join(t.TempDir(), "test.bak")
	if err := os.WriteFile(backupFile, gzipped(t, testDump), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Restore(backupFile, databaseFile); err != nil {
		t.Fatal(err)
	}

	// Checked before the database is opened, which would remove or replay it.
	for _, suffix := range []string{"-wal", "-shm", ".restoring", ".restoring-journal"} {
		if DoesFileExists(databaseFile + suffix) {
			t.Errorf("a stale %s file is left beside the restored database", suffix)
		}
	}
	if value := readTestValue(t, databaseFile); value != "restored" {
		t.Errorf("value = %q, want restored", value)
	}

	kept, err := filepath.Glob(databaseFile + ".before-restore-*Z")
	if err != nil || len(kept) != 1 {
		t.Fatalf("kept databases = %v (%v), want one", kept, err)
	}
	if value := readTestValue(t, kept[0]); value != "latest" {
		t.Errorf("value in the kept database = %q, want latest", value)
	}
}

func TestRestoreWithoutExistingDatabase(t *testing.T) {
	directory := t.TempDir()
	backupFile := filepath.Join(directory, "test.bak")
	if err := os.WriteFile(backupFile, gzipped(t, testDump), 0o600); err != nil {
		t.Fatal(err)
	}

	databaseFile := filepath.Join(directory, "test.db")
	if err := Restore(backupFile, databaseFile); err != nil {
		t.Fatal(err)
	}
	if value := readTestValue(t, databaseFile); value != "restored" {
		t.Errorf("value = %q, want restored", value)
	}
	if kept, _ := filepath.Glob(databaseFile + ".before-restore-*"); len(kept) != 0 {
		t.Errorf("kept databases = %v, want none", kept)
	}
}

// replaceInTest swaps a file operation for the duration of a test.
func replaceInTest(t *testing.T, operation *func(string, string) error, replacement func(string, string) error) {
	t.Helper()
	original := *operation
	*operation = replacement
	t.Cleanup(func() { *operation = original })
}

func noHardLinks(source, destination string) error {
	if !DoesFileExists(source) {
		return &os.LinkError{Op: "link", Old: source, New: destination, Err: os.ErrNotExist}
	}
	return &os.LinkError{Op: "link", Old: source, New: destination, Err: errors.ErrUnsupported}
}

// damageDatabase makes a database unreadable, so its log can't be merged.
func damageDatabase(t *testing.T, databaseFile string) {
	t.Helper()
	for _, suffix := range []string{"", "-wal"} {
		if err := os.WriteFile(databaseFile+suffix, bytes.Repeat([]byte("damaged "), 1024), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// A crash can come at any time. Right before the restored database takes over,
// the old one has to be in place and complete, and so does the kept copy.
func TestReplacementLeavesNoMomentWithoutDatabase(t *testing.T) {
	for name, link := range map[string]func(string, string) error{"with links": os.Link, "without links": noHardLinks} {
		t.Run(name, func(t *testing.T) {
			databaseFile := filepath.Join(t.TempDir(), "test.db")
			createTestDatabase(t, databaseFile)
			backupFile := filepath.Join(t.TempDir(), "test.bak")
			if err := os.WriteFile(backupFile, gzipped(t, testDump), 0o600); err != nil {
				t.Fatal(err)
			}

			renames := 0
			replaceInTest(t, &linkFile, link)
			replaceInTest(t, &renameFile, func(source, destination string) error {
				renames++
				// Look at copies, because opening a database can change it.
				crashed := filepath.Join(t.TempDir(), "crashed.db")
				if err := Copy(databaseFile, crashed); err != nil {
					t.Fatal("there is no database at its path:", err)
				}
				if value := readTestValue(t, crashed); value != "latest" {
					t.Errorf("value after a crash = %q, want latest", value)
				}
				if DoesFileExists(databaseFile + "-wal") {
					t.Error("a crash after the rename would leave the old log beside the new database")
				}
				return os.Rename(source, destination)
			})
			if err := Restore(backupFile, databaseFile); err != nil {
				t.Fatal(err)
			}

			if renames != 1 {
				t.Errorf("%d renames, want only the one that replaces the database", renames)
			}
			if value := readTestValue(t, databaseFile); value != "restored" {
				t.Errorf("value = %q, want restored", value)
			}
			kept, _ := filepath.Glob(databaseFile + ".before-restore-*Z")
			if len(kept) != 1 {
				t.Fatalf("kept databases = %v, want one", kept)
			}
			if value := readTestValue(t, kept[0]); value != "latest" {
				t.Errorf("value in the kept database = %q, want latest", value)
			}
		})
	}
}

func TestDamagedDatabaseIsKeptWithItsLog(t *testing.T) {
	directory := t.TempDir()
	databaseFile := filepath.Join(directory, "test.db")
	createTestDatabase(t, databaseFile)
	damageDatabase(t, databaseFile)
	before := readDirectory(t, directory)

	restoredFile := filepath.Join(t.TempDir(), "restored.db")
	if err := createDatabase(restoredFile, strings.NewReader(testDump)); err != nil {
		t.Fatal(err)
	}
	if err := replaceDatabase(restoredFile, databaseFile); err != nil {
		t.Fatal(err)
	}

	if DoesFileExists(databaseFile + "-wal") {
		t.Error("the old log is left beside the restored database")
	}
	if value := readTestValue(t, databaseFile); value != "restored" {
		t.Errorf("value = %q, want restored", value)
	}
	for _, suffix := range []string{"", "-wal"} {
		kept, _ := filepath.Glob(databaseFile + ".before-restore-*Z" + suffix)
		if len(kept) != 1 {
			t.Fatalf("kept files = %v, want one", kept)
		}
		if content, err := os.ReadFile(kept[0]); err != nil || string(content) != before["test.db"+suffix] {
			t.Errorf("the kept %s is not the original (%v)", kept[0], err)
		}
	}
}

func TestFailedReplacementLeavesTheOldDatabase(t *testing.T) {
	failures := map[string]error{
		"mounted as a single file": syscall.EBUSY,
		"another reason":           os.ErrPermission,
	}
	for name, failure := range failures {
		for _, isDamaged := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, damaged %t", name, isDamaged), func(t *testing.T) {
				directory := t.TempDir()
				databaseFile := filepath.Join(directory, "test.db")
				createTestDatabase(t, databaseFile)
				if isDamaged {
					damageDatabase(t, databaseFile)
				}
				before := readDirectory(t, directory)

				replaceInTest(t, &renameFile, func(source, destination string) error {
					return &os.LinkError{Op: "rename", Old: source, New: destination, Err: failure}
				})
				err := replaceDatabase(filepath.Join(t.TempDir(), "restored.db"), databaseFile)
				if err == nil {
					t.Fatal("a failed rename reported success")
				}
				if explains := strings.Contains(err.Error(), "Mount the directory"); explains != (failure == syscall.EBUSY) {
					t.Errorf("error = %q", err)
				}

				if kept, _ := filepath.Glob(databaseFile + ".before-restore-*"); len(kept) != 0 {
					t.Errorf("copies were left behind: %v", kept)
				}
				if !isDamaged {
					if value := readTestValue(t, databaseFile); value != "latest" {
						t.Errorf("value = %q, want latest", value)
					}
					return
				}
				after := readDirectory(t, directory)
				for _, file := range []string{"test.db", "test.db-wal"} {
					if after[file] != before[file] {
						t.Errorf("%s was changed", file)
					}
				}
			})
		}
	}
}
