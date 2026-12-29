package config

import (
	"os"
	"path/filepath"
	"strings"
)

// legacyDatabaseFileName is the name the database had before the project was
// renamed. An existing install keeps using its file instead of starting empty.
const legacyDatabaseFileName = "owncast.db"

// ResolveDatabaseFilePath returns the database file to open. It is the default
// path, unless only a database with the old name exists next to it.
func ResolveDatabaseFilePath(defaultPath string) string {
	if fileExists(defaultPath) {
		return defaultPath
	}
	legacyPath := filepath.Join(filepath.Dir(defaultPath), legacyDatabaseFileName)
	if fileExists(legacyPath) {
		return legacyPath
	}
	return defaultPath
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// BackupNames returns what the names of backups begin with: the name of the
// project, and the one it had before.
func BackupNames() []string {
	return []string{withoutExtension(GetDefaults().DatabaseFilePath), withoutExtension(legacyDatabaseFileName)}
}

func withoutExtension(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}
