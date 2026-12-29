package utils

import (
	"bufio"
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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

	dump, err := openBackup(backupFile)
	if err != nil {
		return fmt.Errorf("unable to read backup file %w", err)
	}
	defer dump.Close()

	// Replace the database itself when the path is a link to it.
	if target, err := filepath.EvalSymlinks(databaseFile); err == nil {
		databaseFile = target
	}

	// An earlier restore can have been interrupted.
	restoredFile := databaseFile + ".restoring"
	removeDatabase(restoredFile)
	defer removeDatabase(restoredFile)

	if err := createDatabase(restoredFile, dump); err != nil {
		return fmt.Errorf("unable to restore backup file %s: %w", backupFile, err)
	}
	return replaceDatabase(restoredFile, databaseFile)
}

// backup is the SQL in a backup file.
type backup struct {
	*gzip.Reader
	file *os.File
}

func (b *backup) Close() error { return errors.Join(b.Reader.Close(), b.file.Close()) }

func openBackup(backupFile string) (*backup, error) {
	file, err := os.Open(backupFile) //nolint:gosec // G304: the operator names it
	if err != nil {
		return nil, err
	}
	compressed, err := gzip.NewReader(bufio.NewReader(file))
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	// Older DJL Stream backups can contain trailing bytes from an untruncated overwrite.
	compressed.Multistream(false)
	return &backup{Reader: compressed, file: file}, nil
}

// createDatabase creates a new database by executing the raw SQL, and checks it.
func createDatabase(databaseFile string, dump io.Reader) error {
	// The database holds secrets, so nobody else may read it.
	if err := createPrivate(databaseFile); err != nil {
		return err
	}

	db, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	for statement, err := range statements(dump) {
		if err != nil {
			return err
		}
		if _, err := db.Exec(statement); err != nil {
			return err
		}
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
// There is a database at databaseFile at every moment: without one, a server
// that starts after a crash would silently create an empty database.
func replaceDatabase(restoredFile string, databaseFile string) error {
	keptFile := fmt.Sprintf("%s.before-restore-%s", databaseFile, time.Now().UTC().Format("20060102T150405Z"))
	if DoesFileExists(keptFile) {
		return fmt.Errorf("%s already exists. Try again in a second", keptFile)
	}

	if err := keepDatabase(databaseFile, keptFile); err != nil {
		removeDatabase(keptFile)
		return fmt.Errorf("unable to keep the current database: %w", err)
	}

	// With its log merged the old database is complete in a single file, so
	// removing the log below loses nothing. Only a damaged one can't be merged.
	if err := mergeLog(databaseFile); err != nil {
		log.Warnln("The current database can't be opened. It is kept as it is:", err)
	}

	// SQLite would apply a log that is left behind to the new database.
	for _, suffix := range databaseFileSuffixes[1:] {
		if err := os.Remove(databaseFile + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			putBackLog(keptFile, databaseFile)
			return fmt.Errorf("unable to set the log of the current database aside: %w", err)
		}
	}
	if err := renameFile(restoredFile, databaseFile); err != nil {
		putBackLog(keptFile, databaseFile)
		if errors.Is(err, syscall.EBUSY) {
			return fmt.Errorf("%s can't be replaced because it is mounted as a single file, for example in a container. Your database was not changed. Mount the directory it is in instead of the file, and restore again", databaseFile)
		}
		return fmt.Errorf("unable to move the restored database into place: %w", err)
	}

	if DoesFileExists(keptFile) {
		log.Infoln("The previous database was kept as", keptFile)
	}
	return nil
}

// Replaced in tests.
var (
	linkFile   = os.Link
	renameFile = os.Rename
)

// mergeLog moves the changes that are only in the write-ahead log into the
// database. Closing the database then removes the log.
func mergeLog(databaseFile string) error {
	if !DoesFileExists(databaseFile) || !DoesFileExists(databaseFile+"-wal") {
		return nil
	}
	db, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	return err
}

// putBackLog undoes a replacement that failed and removes what was kept.
func putBackLog(keptFile string, databaseFile string) {
	for _, suffix := range databaseFileSuffixes[1:] {
		if DoesFileExists(databaseFile + suffix) {
			continue
		}
		if err := copyToDisk(keptFile+suffix, databaseFile+suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Errorf("Unable to put back a file of the database. Copy %s to %s. %s", keptFile+suffix, databaseFile+suffix, err)
			return
		}
	}
	removeDatabase(keptFile)
}

// keepDatabase gives the database a second name, or copies it where the file
// system has no hard links. Its logs are always copied, because SQLite empties
// or deletes the originals. Applying them again to a database they were already
// merged into changes nothing.
func keepDatabase(databaseFile string, keptFile string) error {
	err := linkFile(databaseFile, keptFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		err = copyToDisk(databaseFile, keptFile)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	for _, suffix := range []string{"-wal", "-journal"} {
		if err := copyToDisk(databaseFile+suffix, keptFile+suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// copyToDisk copies a file and waits until the copy is safely on disk.
func copyToDisk(source string, destination string) error {
	in, err := os.Open(source) // nolint:gosec
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // nolint:gosec
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func removeDatabase(databaseFile string) {
	for _, suffix := range databaseFileSuffixes {
		_ = os.Remove(databaseFile + suffix)
	}
}

// Backup writes a backup of the database to a file, and logs it when that fails.
func Backup(db *sql.DB, backupFile string) {
	if err := WriteBackup(db, backupFile); err != nil {
		log.Errorln("unable to back up the database to file", err)
	}
}

// Files that are on their way end like this. One that is left behind by a crash is
// removed by the next backup.
const (
	copySuffix    = ".copy.tmp"
	writingSuffix = ".writing.tmp"
)

// throughDisk is replaced in tests.
var throughDisk = func(file *os.File) io.Writer { return file }

// WriteBackup writes a backup of the database to a file, as gzipped SQL. The file
// is replaced only by a complete one, so on an error the one before is still there.
//
// Reading table after table takes a while, and others write in the meantime. So
// the SQL is made from a copy of the database as it was at one moment.
func WriteBackup(db *sql.DB, backupFile string) error {
	log.Traceln("Backing up database to", backupFile)
	if err := os.MkdirAll(filepath.Dir(backupFile), 0o700); err != nil {
		return fmt.Errorf("the backup directory: %w", err)
	}

	databaseCopy := backupFile + copySuffix
	removeDatabase(databaseCopy)
	defer removeDatabase(databaseCopy)
	if err := copyDatabase(db, databaseCopy); err != nil {
		return fmt.Errorf("copying the database: %w", err)
	}

	writing := backupFile + writingSuffix
	_ = os.Remove(writing)
	defer os.Remove(writing)
	if err := writeSQL(databaseCopy, writing); err != nil {
		return fmt.Errorf("writing the backup: %w", err)
	}
	return os.Rename(writing, backupFile)
}

// copyDatabase makes a copy of the database as it is now.
func copyDatabase(db *sql.DB, destination string) error {
	var sequence int
	var name, databaseFile string
	if err := db.QueryRow("SELECT seq, name, file FROM pragma_database_list WHERE name = 'main'").Scan(&sequence, &name, &databaseFile); err != nil {
		return err
	}
	// The server has a single connection, and everybody would wait for the copy. A
	// database in memory can only be read through its own.
	if databaseFile != "" {
		own, err := sql.Open("sqlite3", databaseURL(databaseFile, ""))
		if err != nil {
			return err
		}
		defer own.Close()
		db = own
	}

	// SQLite fills an empty file, and would let everybody read one that it creates.
	if err := createPrivate(destination); err != nil {
		return err
	}
	_, err := db.Exec("VACUUM INTO ?", destination)
	return err
}

// databaseURL is the address that SQLite opens a file by. The path has to be
// absolute. On Windows it begins with a drive, which must not end up as the host.
func databaseURL(file, options string) string {
	path := filepath.ToSlash(file)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path, RawQuery: options}).String()
}

func createPrivate(name string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint:gosec // G304: always beside the database or its backup
	if err != nil {
		return err
	}
	return file.Close()
}

// writeSQL writes a database as gzipped SQL, and waits until it is on the disk.
func writeSQL(databaseFile, destination string) error {
	db, err := sql.Open("sqlite3", databaseFile)
	if err != nil {
		return err
	}
	defer db.Close()

	file, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint:gosec // G304: always beside the backup
	if err != nil {
		return err
	}
	defer file.Close()

	compressed, err := gzip.NewWriterLevel(throughDisk(file), gzip.BestCompression)
	if err != nil {
		return err
	}
	// The dump does not look at every error of what it writes to. This keeps the
	// first one until the end.
	out := bufio.NewWriter(compressed)
	if err := sqlite3dump.DumpDB(db, out); err != nil {
		return err
	}
	if err := out.Flush(); err != nil {
		return err
	}
	if err := compressed.Close(); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	return file.Close()
}
