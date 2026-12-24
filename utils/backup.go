package utils

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/schollz/sqlite3dump"
	log "github.com/sirupsen/logrus"
)

// databaseFileSuffixes are the files SQLite keeps for one database: the
// database, its write-ahead log and index, and its rollback journal.
var databaseFileSuffixes = []string{"", "-wal", "-shm", "-journal"}

// restoredTables exist in the database of every version that can be upgraded.
var restoredTables = []string{"datastore", "messages"}

// Restore will attempt to restore the database using a specified backup file.
// The backup is restored to a new file and checked before it takes the place of
// the current database, which is kept beside it under another name. On an error
// the current database is still in use, unchanged.
func Restore(backupFile string, databaseFile string) error {
	log.Printf("Restoring database backup %s to %s", backupFile, databaseFile)

	rawSQL, err := readBackup(backupFile)
	if err != nil {
		return fmt.Errorf("unable to read backup file %w", err)
	}

	// Replace the database itself when the path is a link to it.
	if target, err := filepath.EvalSymlinks(databaseFile); err == nil {
		databaseFile = target
	}

	// An earlier restore can have been interrupted.
	restoredFile := databaseFile + ".restoring"
	removeDatabase(restoredFile)
	defer removeDatabase(restoredFile)

	if err := createDatabase(restoredFile, rawSQL); err != nil {
		return fmt.Errorf("unable to restore backup file %s: %w", backupFile, err)
	}
	return replaceDatabase(restoredFile, databaseFile)
}

func readBackup(backupFile string) (string, error) {
	data, err := os.ReadFile(backupFile) // nolint
	if err != nil {
		return "", err
	}

	gz, err := gzip.NewReader(bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}
	// Older DJL Stream backups can contain trailing bytes from an untruncated overwrite.
	gz.Multistream(false)
	defer gz.Close()

	var b bytes.Buffer
	if _, err := io.Copy(&b, gz); err != nil { // nolint
		return "", err
	}
	return b.String(), nil
}

// createDatabase creates a new database by executing the raw SQL, and checks it.
func createDatabase(databaseFile string, rawSQL string) error {
	// The database holds secrets, so nobody else may read it.
	f, err := os.OpenFile(databaseFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // nolint:gosec
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	db, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(rawSQL); err != nil {
		return err
	}
	return checkDatabase(db)
}

func checkDatabase(db *sql.DB) error {
	// A dump that was cut off leaves its transaction open. Ending it here
	// makes the tables below disappear again.
	_, _ = db.Exec("ROLLBACK")

	var result string
	if err := db.QueryRow("PRAGMA integrity_check(1)").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("the database is damaged: %s", result)
	}

	for _, table := range restoredTables {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("it is not a complete DJL Stream backup, the table %s is missing", table)
		}
	}
	return nil
}

// replaceDatabase moves the restored database into place and keeps the old one.
func replaceDatabase(restoredFile string, databaseFile string) error {
	keptFile := fmt.Sprintf("%s.before-restore-%s", databaseFile, time.Now().UTC().Format("20060102T150405Z"))
	if DoesFileExists(keptFile) {
		return fmt.Errorf("%s already exists. Try again in a second", keptFile)
	}

	// All files of the old database move together. Its log can hold the latest
	// changes, and SQLite could apply a log left behind to the new database.
	var moved []string
	undo := func() {
		for _, suffix := range moved {
			if err := os.Rename(keptFile+suffix, databaseFile+suffix); err != nil {
				log.Errorf("Unable to move the database back. Rename %s to %s. %s", keptFile+suffix, databaseFile+suffix, err)
			}
		}
	}
	for _, suffix := range databaseFileSuffixes {
		err := os.Rename(databaseFile+suffix, keptFile+suffix)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			undo()
			return fmt.Errorf("unable to set the current database aside: %w", err)
		}
		moved = append(moved, suffix)
	}

	if err := os.Rename(restoredFile, databaseFile); err != nil {
		undo()
		return fmt.Errorf("unable to move the restored database into place: %w", err)
	}

	if DoesFileExists(keptFile) {
		log.Infoln("The previous database was kept as", keptFile)
	}
	return nil
}

func removeDatabase(databaseFile string) {
	for _, suffix := range databaseFileSuffixes {
		_ = os.Remove(databaseFile + suffix)
	}
}

// Backup will backup the provided instance of the database to the specified file.
func Backup(db *sql.DB, backupFile string) {
	log.Traceln("Backing up database to", backupFile)

	backupDirectory := filepath.Dir(backupFile)

	if !DoesFileExists(backupDirectory) {
		err := os.MkdirAll(backupDirectory, 0o700)
		if err != nil {
			log.Errorln("unable to create backup directory. check permissions and ownership.", backupDirectory, err)
			return
		}
	}

	// Dump the entire database as plain text sql
	var b bytes.Buffer
	out := bufio.NewWriter(&b)
	if err := sqlite3dump.DumpDB(db, out); err != nil {
		handleError(err)
		return
	}
	_ = out.Flush()

	// Create a new backup file
	f, err := os.OpenFile(backupFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) // nolint
	if err != nil {
		handleError(err)
		return
	}
	defer f.Close()

	// Create a gzip compression writer
	w, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		handleError(err)
		return
	}

	// Write compressed data
	if _, err := w.Write(b.Bytes()); err != nil {
		handleError(err)
		return
	}

	if err := w.Close(); err != nil {
		handleError(err)
		return
	}
}

func handleError(err error) {
	log.Errorln("unable to back up the database to file", err)
}
