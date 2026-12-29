// Package datastore is the database root for the rest of the
// application. SetupPersistence opens the SQLite file, runs migrations,
// and returns a constructed *Datastore so main.go can inject it through
// every *repository.New and into the service Deps structs that need
// direct database access. No package-level handle is retained — the
// composition root owns the lifetime.
package datastore

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/persistence/migrations"
	"github.com/Anthonysu798/djl-stream/utils"
)

// SetupPersistence opens the datastore file (or an in-memory database
// when file == ":memory:"), runs migrations, starts the periodic backup
// goroutine, and returns the constructed *Datastore. backupDirectory is
// the directory where the current and retained hourly backups are written.
// The returned value is the sole handle to the database — main.go
// threads it through every consumer.
func SetupPersistence(file, backupDirectory string) (*Datastore, error) {
	// Allow support for in-memory databases for tests.

	var db *sql.DB

	if file == ":memory:" {
		inMemoryDb, err := sql.Open("sqlite3", file)
		if err != nil {
			log.Fatal(err.Error())
		}
		db = inMemoryDb
	} else {
		// Create empty DB file if it doesn't exist.
		if !utils.DoesFileExists(file) {
			log.Traceln("Creating new database at", file)

			createdFile, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // G304: the operator chooses the file
			if err != nil {
				log.Fatal(err.Error())
			}
			if err := createdFile.Close(); err != nil {
				log.Fatal(err.Error())
			}
		}

		onDiskDb, err := sql.Open("sqlite3", fmt.Sprintf("file:%s?_cache_size=10000&cache=shared&_journal_mode=WAL", file))
		if err != nil {
			return nil, err
		}
		db = onDiskDb
		db.SetMaxOpenConns(1)
	}

	// Some SQLite optimizations
	_, _ = db.Exec("pragma journal_mode = WAL")
	_, _ = db.Exec("pragma synchronous = normal")
	_, _ = db.Exec("pragma temp_store = memory")
	_, _ = db.Exec("pragma wal_checkpoint(full)")

	// Bring the schema up to date. The migrations package owns all table
	// creation and schema changes; existing pre-goose installs are caught up
	// automatically by its legacy-bridge step.
	if err := migrations.Run(db, backupDirectory); err != nil {
		return nil, fmt.Errorf("running database migrations: %w", err)
	}

	dataStore := &Datastore{}
	dataStore.Setup(db)

	backup := &hourlyBackup{db: db, directory: backupDirectory}
	dbBackupTicker := time.NewTicker(time.Hour)
	go func() {
		for backupTime := range dbBackupTicker.C {
			backup.run(backupTime)
		}
	}()

	return dataStore, nil
}

const (
	databaseBackupFileName      = "djl-stream-db.bak"
	databaseBackupHistoryPrefix = "djl-stream-db-"
	databaseBackupHistorySuffix = ".bak"
	maxDatabaseBackups          = 24
)

// hourlyBackup keeps the latest backup and the ones of the hours before.
type hourlyBackup struct {
	db        *sql.DB
	directory string
	failed    bool
}

func (b *hourlyBackup) run(now time.Time) {
	err := b.make(now)
	switch {
	case err != nil:
		log.Errorln("The hourly backup of the database failed. The backups from before are still there:", err)
	case b.failed:
		log.Infoln("The hourly backup of the database works again.")
	}
	b.failed = err != nil
}

// make writes the new backup before it touches the others. So a backup that fails
// again and again never pushes out the good ones.
func (b *hourlyBackup) make(now time.Time) error {
	latest := filepath.Join(b.directory, databaseBackupFileName)
	next := latest + ".next.tmp"
	if err := utils.WriteBackup(b.db, next); err != nil {
		return err
	}
	defer os.Remove(next)

	if utils.DoesFileExists(latest) {
		history := filepath.Join(b.directory,
			databaseBackupHistoryPrefix+now.UTC().Format("20060102T150405Z")+databaseBackupHistorySuffix)
		if err := keepAs(latest, history); err != nil {
			return fmt.Errorf("keeping the backup from before: %w", err)
		}
	}
	if err := os.Rename(next, latest); err != nil {
		return err
	}
	return b.prune()
}

// keepAs gives a file a second name, or copies it where the file system can't do
// that.
func keepAs(file, name string) error {
	if err := os.Link(file, name); err == nil || errors.Is(err, os.ErrExist) {
		return err
	}
	if err := utils.Copy(file, name); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

// prune removes the oldest backups.
func (b *hourlyBackup) prune() error {
	entries, err := os.ReadDir(b.directory)
	if err != nil {
		return err
	}

	var historyFiles []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), databaseBackupHistoryPrefix) || !strings.HasSuffix(entry.Name(), databaseBackupHistorySuffix) {
			continue
		}
		historyFiles = append(historyFiles, entry.Name())
	}
	sort.Strings(historyFiles)

	for len(historyFiles) > maxDatabaseBackups-1 {
		if err := os.Remove(filepath.Join(b.directory, historyFiles[0])); err != nil {
			return fmt.Errorf("removing an old backup: %w", err)
		}
		historyFiles = historyFiles[1:]
	}
	return nil
}
