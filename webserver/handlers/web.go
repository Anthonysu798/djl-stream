package handlers

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/Anthonysu798/djl-stream/static"
)

// hashedWebFiles is where the web build puts every file whose name changes with
// its content.
const hashedWebFiles = "_next/static/"

var (
	webFiles     = static.GetWeb()
	staticServer = http.FileServer(http.FS(webFiles))
	// webETags holds the ETag of each file that was asked for, by name.
	webETags sync.Map
)

// serveWeb will serve web assets.
func serveWeb(w http.ResponseWriter, r *http.Request) {
	setWebCaching(w, r.URL.Path)
	staticServer.ServeHTTP(w, r)
}

// setWebCaching lets browsers keep a hashed file for good and has them ask
// about every other file, so an upgrade is never hidden by an old copy.
func setWebCaching(w http.ResponseWriter, urlPath string) {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if strings.HasSuffix(urlPath, "/") {
		name = path.Join(name, "index.html")
	}

	etag := webETag(name)
	if etag == "" {
		return
	}

	w.Header().Set("ETag", etag)
	if strings.HasPrefix(name, hashedWebFiles) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
}

// webETag returns the ETag of an embedded file, or nothing when there is no such
// file. It is weak because the compressed and the plain answer share it.
func webETag(name string) string {
	if etag, ok := webETags.Load(name); ok {
		return etag.(string)
	}

	data, err := fs.ReadFile(webFiles, name)
	if err != nil {
		return ""
	}

	etag := fmt.Sprintf(`W/"%x"`, sha256.Sum256(data))
	webETags.Store(name, etag)
	return etag
}
