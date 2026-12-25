package events

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Every chat renders its messages at the same time as the others, also while
// the admin adds an emoji.
func TestCustomEmojiAreRendered(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(config.CustomEmojiPath, 0o750); err != nil {
		t.Fatal(err)
	}
	add := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(config.CustomEmojiPath, name+".png"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := datastore.UpdateEmojiList(true); err != nil {
			t.Fatal(err)
		}
	}
	add("Wave")

	var wait sync.WaitGroup
	for range 8 {
		wait.Go(func() {
			for range 20 {
				if body := RenderAndSanitize("hello :wave:"); !strings.Contains(body, `<img src="/img/emoji/Wave.png" class="emoji"`) {
					t.Errorf("rendered as %s", body)
				}
			}
		})
	}
	wait.Wait()

	if body := RenderAndSanitize(":later:"); body != "<p>:later:</p>" {
		t.Errorf("before it is there: %s", body)
	}
	add("Later")
	if body := RenderAndSanitize(":later:"); !strings.Contains(body, "Later.png") {
		t.Errorf("once it is there: %s", body)
	}
}
