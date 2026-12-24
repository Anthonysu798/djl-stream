package static

import (
	"io"
	"sync"
	"testing"
)

func TestWebIndexTemplateIsSharedSafely(t *testing.T) {
	first, err := GetWebIndexTemplate()
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			tmpl, err := GetWebIndexTemplate()
			if err != nil || tmpl != first {
				t.Errorf("got template %p and error %v, want %p", tmpl, err, first)
				return
			}
			content := map[string]string{"Name": "Test", "StatusJSON": "{}", "ServerConfigJSON": "{}"}
			if err := tmpl.Execute(io.Discard, content); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}
