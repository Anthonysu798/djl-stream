//go:build !windows

package utils

import (
	"os"
	"syscall"
)

// openItself opens a file or directory, but not what a link leads to, and does not
// wait for the other end of a pipe.
func openItself(name string) (*os.File, error) {
	return os.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0) //nolint:gosec // G304: found beside the database or its backups
}
