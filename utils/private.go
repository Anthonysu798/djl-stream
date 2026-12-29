package utils

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	log "github.com/sirupsen/logrus"
)

// backupPrefix is what the names of the backups begin with.
const backupPrefix = "djl-stream"

// KeepPrivate takes away what others on this machine may do with the database and
// its backups, which hold the email addresses and stream keys of everybody. Older
// versions left them readable. The directories of the server itself are closed as
// well. Any other one that was chosen for the database or the backups can be shared
// with other programs, so there it is only about the files of the server.
func KeepPrivate(dataDirectory, databaseFile, backupDirectory string) {
	if runtime.GOOS == "windows" {
		return
	}
	names := append([]string{dataDirectory}, databaseFiles(databaseFile)...)
	names = append(names, backupFiles(backupDirectory, isWithin(dataDirectory, backupDirectory))...)

	var problems []error
	for _, name := range names {
		if err := closeToOthers(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			problems = append(problems, err)
		}
	}
	if len(problems) > 0 {
		log.Warnln("Others on this machine may be able to read the database or its backups, because their permissions can't be changed:", errors.Join(problems...))
	}
}

// databaseFiles returns the database, its logs and what a restore has kept, whose
// names all begin like the first.
func databaseFiles(databaseFile string) []string {
	directory := filepath.Dir(databaseFile)
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), filepath.Base(databaseFile)) {
			names = append(names, filepath.Join(directory, entry.Name()))
		}
	}
	return names
}

// backupFiles returns everything in a directory that is only for backups, and
// otherwise the backups in it.
func backupFiles(directory string, isOurs bool) []string {
	var names []string
	_ = filepath.WalkDir(directory, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			// There may be no backup yet.
			return nil //nolint:nilerr // the rest still counts
		case isOurs && (entry.IsDir() || entry.Type().IsRegular()):
			names = append(names, name)
		case entry.IsDir() && name != directory:
			return fs.SkipDir
		case entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), backupPrefix):
			names = append(names, name)
		}
		return nil
	})
	return names
}

// closeToOthers leaves a file or directory to its owner.
func closeToOthers(name string) error {
	info, err := os.Stat(name)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0o077 == 0 {
		return nil
	}
	return os.Chmod(name, info.Mode().Perm()&0o700)
}

func isWithin(directory, name string) bool {
	outer, outerErr := filepath.Abs(directory)
	inner, innerErr := filepath.Abs(name)
	if outerErr != nil || innerErr != nil {
		return false
	}
	relative, err := filepath.Rel(outer, inner)
	return err == nil && relative != "." && filepath.IsLocal(relative)
}
