package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDatabaseFilePath(t *testing.T) {
	const currentName = "djl-stream.db"
	tests := map[string]struct {
		existing []string
		want     string
	}{
		"new install":                 {nil, currentName},
		"current database":            {[]string{currentName}, currentName},
		"database with the old name":  {[]string{legacyDatabaseFileName}, legacyDatabaseFileName},
		"both, the current name wins": {[]string{legacyDatabaseFileName, currentName}, currentName},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range test.existing {
				if err := os.WriteFile(filepath.Join(dir, file), []byte("x"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got := ResolveDatabaseFilePath(filepath.Join(dir, currentName))
			if want := filepath.Join(dir, test.want); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestBackupNames(t *testing.T) {
	names := BackupNames()
	if len(names) != 2 || names[0] != "djl-stream" || names[1]+".db" != legacyDatabaseFileName {
		t.Errorf("the names are %q", names)
	}
}
