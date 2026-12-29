package utils

import (
	"io/fs"
	"os"
)

// openItself opens nothing, because Windows has no such modes. Who can read a file
// there depends on its directory.
func openItself(string) (*os.File, error) {
	return nil, fs.ErrNotExist
}
