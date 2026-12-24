package static

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/pkg/errors"
)

// The 'all:' prefix is used to include all files and subdirectories under 'web/'.
// This avoids errors if optional subdirectories (e.g., 'web/_next') are missing.
//
//go:embed all:web/*
var webFiles embed.FS

// GetWeb will return an embedded filesystem reference to the admin web app.
func GetWeb() fs.FS {
	wf, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	return wf
}

//go:embed img/emoji/*
var emojiFiles embed.FS

// GetEmoji will return the emoji files.
func GetEmoji() fs.FS {
	ef, err := fs.Sub(emojiFiles, "img/emoji")
	if err != nil {
		log.Fatal(err)
	}
	return ef
}

// parseWebIndex runs once: the page is large and embedded in the binary, so it
// cannot change while the server runs.
var parseWebIndex = sync.OnceValues(func() (*template.Template, error) {
	t, err := template.ParseFS(GetWeb(), "index.html")
	return t, errors.Wrap(err, "unable to open index.html template")
})

// GetWebIndexTemplate will return the template of the web app's index page. All
// callers share it, so only execute it.
func GetWebIndexTemplate() (*template.Template, error) {
	return parseWebIndex()
}

//go:embed offline-v2.ts
var offlineVideoSegment []byte

// GetOfflineSegment will return the offline video segment data.
func GetOfflineSegment() []byte {
	return getFileSystemStaticFileOrDefault("offline-v2.ts", offlineVideoSegment)
}

//go:embed img/logo.png
var logo []byte

// GetLogo will return the logo data.
func GetLogo() []byte {
	return getFileSystemStaticFileOrDefault("img/logo.png", logo)
}

//go:embed favicon.png
var favicon []byte

// GetFavicon will return the favicon data.
func GetFavicon() []byte {
	return getFileSystemStaticFileOrDefault("favicon.png", favicon)
}

func getFileSystemStaticFileOrDefault(path string, defaultData []byte) []byte {
	fullPath := filepath.Join("static", path)
	data, err := os.ReadFile(fullPath) //nolint: gosec
	if err != nil {
		return defaultData
	}

	return data
}

//go:embed metadata.html.tmpl
var botMetadataTemplate embed.FS

// GetBotMetadataTemplate will return the bot/scraper metadata template.
func GetBotMetadataTemplate() (*template.Template, error) {
	name := "metadata.html.tmpl"
	t, err := template.ParseFS(botMetadataTemplate, name)
	tmpl := template.Must(t, err)
	return tmpl, err
}

//go:embed private.html.tmpl
var privatePreviewTemplate embed.FS

// GetPrivatePreviewTemplate returns the page that a link to a private stream is
// previewed with.
func GetPrivatePreviewTemplate() (*template.Template, error) {
	return template.ParseFS(privatePreviewTemplate, "private.html.tmpl")
}
