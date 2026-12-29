package utils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	log "github.com/sirupsen/logrus"
)

// PrivateFiles is where the database and its backups are.
type PrivateFiles struct {
	// DataDirectory is only for the server.
	DataDirectory string
	Database      string
	Backups       string
	// BackupNames are what the names of backups can begin with.
	BackupNames []string
}

// Protect takes away what others on this machine may do with the database and its
// backups, which hold the email addresses and stream keys of everybody. Older
// versions left them readable. The directories of the server itself are closed as
// well. Any other one that was chosen for the database or the backups can be shared
// with other programs, so there it is only about the files of the server.
//
// It can fail, for example on a mounted volume or with files of another user. That
// is logged and nothing more, because the server works all the same.
//
// It has to come before the database is opened: closing a file takes away the locks
// that SQLite has on it in the same process.
func (p PrivateFiles) Protect() {
	if err := p.protect(); err != nil {
		log.Warnln("Others on this machine may be able to read the database or its backups, because this could not be changed:", err)
	}
}

func (p PrivateFiles) protect() error {
	// The operator can have made links of these. No other link is followed, as it
	// could lead to a file of somebody else.
	data, dataErr := resolve(p.DataDirectory)
	database, databaseErr := resolve(p.Database)
	backups, backupsErr := resolve(p.Backups)
	problems := []error{dataErr, databaseErr, backupsErr}

	if data != "" {
		problems = append(problems, closeToOthers(data))
	}
	if database != "" {
		problems = append(problems, protectDatabase(database))
	}
	if backups != "" {
		problems = append(problems, p.protectBackups(backups, isWithin(data, backups)))
	}
	return errors.Join(problems...)
}

// protectDatabase is for the database, its logs and what a restore has kept, whose
// names all begin like the first.
func protectDatabase(database string) error {
	directory, name := filepath.Split(database)
	entries, err := os.ReadDir(directory)
	problems := []error{unlessGone(err)}
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), name) {
			problems = append(problems, closeToOthers(filepath.Join(directory, entry.Name())))
		}
	}
	return errors.Join(problems...)
}

// protectBackups is for everything in a directory that is only for backups, and
// otherwise for the backups in it.
func (p PrivateFiles) protectBackups(directory string, isOurs bool) error {
	var problems []error
	err := filepath.WalkDir(directory, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			problems = append(problems, unlessGone(err))
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
		case isOurs && (entry.IsDir() || entry.Type().IsRegular()):
			problems = append(problems, closeToOthers(name))
		case entry.IsDir() && name != directory:
			return fs.SkipDir
		case entry.Type().IsRegular() && p.isBackup(entry.Name()):
			problems = append(problems, closeToOthers(name))
		}
		return nil
	})
	return errors.Join(append(problems, unlessGone(err))...)
}

func (p PrivateFiles) isBackup(name string) bool {
	return strings.HasSuffix(name, ".bak") && slices.ContainsFunc(p.BackupNames, func(beginning string) bool {
		return strings.HasPrefix(name, beginning)
	})
}

// resolve follows the links in a path. It returns nothing for one that does not
// exist yet.
func resolve(name string) (string, error) {
	resolved, err := filepath.EvalSymlinks(name)
	if err != nil {
		return "", unlessGone(err)
	}
	return filepath.Abs(resolved)
}

// closeToOthers leaves a file or directory to its owner. It never follows a link,
// and does nothing with anything else, such as a device.
func closeToOthers(name string) error {
	file, err := openItself(name)
	if err != nil {
		return unlessGone(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if mode := info.Mode(); (mode.IsRegular() || mode.IsDir()) && mode.Perm()&0o077 != 0 {
		if err := file.Chmod(mode.Perm() & 0o700); err != nil {
			return fmt.Errorf("the mode of %s: %w", name, err)
		}
	}
	return nil
}

// unlessGone leaves out that something is not there, since files come and go.
func unlessGone(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func isWithin(directory, name string) bool {
	relative, err := filepath.Rel(directory, name)
	return err == nil && relative != "." && filepath.IsLocal(relative)
}
