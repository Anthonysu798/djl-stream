package datastore

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/utils"
	_ "github.com/mattn/go-sqlite3"
)

func TestBackupDatabaseAtKeepsCurrentAndHistory(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE datastore (key TEXT); CREATE TABLE messages (id TEXT); CREATE TABLE values_table (value TEXT); INSERT INTO values_table VALUES ('old');"); err != nil {
		t.Fatal(err)
	}

	backupDirectory := t.TempDir()
	firstBackupTime := time.Date(2026, 8, 17, 18, 0, 0, 0, time.UTC)
	backup := &hourlyBackup{db: db, directory: backupDirectory}
	backup.run(firstBackupTime)

	if _, err := db.Exec("UPDATE values_table SET value = 'new'"); err != nil {
		t.Fatal(err)
	}
	secondBackupTime := firstBackupTime.Add(time.Hour)
	backup.run(secondBackupTime)

	historyFile := filepath.Join(backupDirectory, "djl-stream-db-20260817T190000Z.bak")
	if _, err := os.Stat(historyFile); err != nil {
		t.Fatalf("history backup missing: %v", err)
	}

	historyDatabase := filepath.Join(t.TempDir(), "history.db")
	if err := utils.Restore(historyFile, historyDatabase); err != nil {
		t.Fatal(err)
	}
	assertBackupValue(t, historyDatabase, "old")

	currentDatabase := filepath.Join(t.TempDir(), "current.db")
	if err := utils.Restore(filepath.Join(backupDirectory, databaseBackupFileName), currentDatabase); err != nil {
		t.Fatal(err)
	}
	assertBackupValue(t, currentDatabase, "new")
}

func TestBackupDatabaseAtPrunesOldHistory(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE values_table (value TEXT)"); err != nil {
		t.Fatal(err)
	}

	backupDirectory := t.TempDir()
	firstBackupTime := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	backup := &hourlyBackup{db: db, directory: backupDirectory}
	for i := range 25 {
		if _, err := db.Exec("DELETE FROM values_table"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO values_table VALUES (?)", fmt.Sprintf("backup-%d", i)); err != nil {
			t.Fatal(err)
		}
		backup.run(firstBackupTime.Add(time.Duration(i) * time.Hour))
	}

	entries, err := os.ReadDir(backupDirectory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != maxDatabaseBackups {
		t.Fatalf("backup file count = %d, want %d", len(entries), maxDatabaseBackups)
	}
	if _, err := os.Stat(filepath.Join(backupDirectory, "djl-stream-db-20260817T010000Z.bak")); !os.IsNotExist(err) {
		t.Fatalf("oldest history backup still exists, stat error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(backupDirectory, "djl-stream-db-20260817T020000Z.bak")); err != nil {
		t.Fatalf("newest retained history backup missing: %v", err)
	}
}

func TestFailingBackupsLeaveTheOthersAlone(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TABLE datastore (key TEXT); CREATE TABLE messages (id TEXT); CREATE TABLE values_table (value TEXT); INSERT INTO values_table VALUES ('good');"); err != nil {
		t.Fatal(err)
	}
	backup := &hourlyBackup{db: db, directory: t.TempDir()}
	start := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	backup.run(start)
	backup.run(start.Add(time.Hour))
	names := func() string {
		entries, err := os.ReadDir(backup.directory)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(entries)
	}
	before := names()

	// Nothing can be read from a database that is closed.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		backup.run(start.Add(time.Duration(i+2) * time.Hour))
	}
	if !backup.failed || names() != before {
		t.Errorf("failed is %v, and there is %s instead of %s", backup.failed, names(), before)
	}
	restored := filepath.Join(t.TempDir(), "restored.db")
	if err := utils.Restore(filepath.Join(backup.directory, databaseBackupFileName), restored); err != nil {
		t.Fatal(err)
	}
	assertBackupValue(t, restored, "good")
}

func assertBackupValue(t *testing.T, databaseFile, want string) {
	t.Helper()
	db, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var got string
	if err := db.QueryRow("SELECT value FROM values_table").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("backup value = %q, want %q", got, want)
	}
}
