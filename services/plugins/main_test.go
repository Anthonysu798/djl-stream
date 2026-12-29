package plugins

import (
	"fmt"
	"os"
	"testing"

	"github.com/tetratelabs/wazero"
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run keeps the compiled engines of the plugins on disk while the tests run. With
// the race detector, compiling one takes up to 20 seconds, and most tests need one
// of their own. Every engine still gets its own runtime and host functions.
func run(m *testing.M) int {
	directory, err := os.MkdirTemp("", "engines")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(directory)
	EngineRuntimeConfig = func() wazero.RuntimeConfig {
		cache, err := wazero.NewCompilationCacheWithDir(directory)
		if err != nil {
			return wazero.NewRuntimeConfig()
		}
		return wazero.NewRuntimeConfig().WithCompilationCache(cache)
	}
	return m.Run()
}
