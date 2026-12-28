package handlers

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

// A channel lives at /<username> and a category at /category/<slug>. The export
// has one page for each kind, which reads the rest from the address.
const (
	channelPage  = "channel/index.html"
	categoryPage = "category/index.html"
)

var (
	channelPath  = regexp.MustCompile(`^/([A-Za-z0-9_]{3,25})/?$`)
	categoryPath = regexp.MustCompile(`^/category/([a-z0-9-]{1,60})/?$`)
)

// channelHandle returns the name in the address of a channel, or nothing for
// another address. The channel may not exist.
func channelHandle(urlPath string) string {
	match := channelPath.FindStringSubmatch(urlPath)
	if match == nil {
		return ""
	}
	if !strings.EqualFold(match[1], models.MainChannelHandle) && models.IsReservedHandle(match[1]) {
		return ""
	}
	return match[1]
}

// categorySlug returns the slug in the address of a category, or nothing for
// another address.
func categorySlug(urlPath string) string {
	if match := categoryPath.FindStringSubmatch(urlPath); match != nil {
		return match[1]
	}
	return ""
}

// serveWebPage serves an exported page under the address that was asked for. The
// file server would redirect to the address of the file.
func serveWebPage(w http.ResponseWriter, r *http.Request, name string, status int) {
	if _, err := fs.Stat(webFiles, name); err != nil {
		notFound(w, r)
		return
	}
	if status == http.StatusOK {
		setWebCaching(w, "/"+strings.TrimSuffix(name, path.Base(name)))
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if serveCompressedWebFile(w, r, name, status) {
		return
	}

	page, err := fs.ReadFile(webFiles, name)
	if err != nil {
		notFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if status != http.StatusOK {
		w.WriteHeader(status)
		_, _ = w.Write(page)
		return
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(page))
}
