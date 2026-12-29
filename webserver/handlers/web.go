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

// missingPage says that there is nothing at an address.
const missingPage = "404.html"

var (
	webFiles     = static.GetWeb()
	staticServer = http.FileServer(http.FS(webFiles))
	// webETags holds the ETag of each file that was asked for, by name.
	webETags sync.Map
)

// serveWeb will serve web assets.
func serveWeb(w http.ResponseWriter, r *http.Request) {
	if !webFileExists(r.URL.Path) {
		if wantsPage(r) {
			serveWebPage(w, r, missingPage, http.StatusNotFound)
		} else {
			notFound(w, r)
		}
		return
	}
	setWebCaching(w, r.URL.Path)
	// The file server sends people from other addresses of a page to the right one.
	name := webFileName(r.URL.Path)
	isPage := path.Base(name) == "index.html"
	if isPage == strings.HasSuffix(r.URL.Path, "/") && serveCompressedWebFile(w, r, name, http.StatusOK) {
		return
	}
	staticServer.ServeHTTP(w, r)
}

// webFileName returns the name of the embedded file that an address stands for.
func webFileName(urlPath string) string {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if strings.HasSuffix(urlPath, "/") {
		name = path.Join(name, "index.html")
	}
	return name
}

// notFound answers without a page. Nobody keeps that answer, because an upgrade
// may bring the file.
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Del("Cache-Control")
	http.NotFound(w, r)
}

// wantsPage reports whether somebody opens an address in a browser, and not a
// program or a page that asks for a file.
func wantsPage(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		strings.Contains(r.Header.Get("Accept"), "text/html")
}

// webFileExists reports whether there is a file or a page at an address. A
// directory without a page counts as nothing, or the file server would list it.
func webFileExists(urlPath string) bool {
	name := path.Join(".", path.Clean("/"+urlPath))
	file, err := fs.Stat(webFiles, name)
	if err == nil && file.IsDir() {
		_, err = fs.Stat(webFiles, path.Join(name, "index.html"))
	}
	return err == nil
}

// setWebCaching lets browsers keep a hashed file for good and has them ask
// about every other file, so an upgrade is never hidden by an old copy.
func setWebCaching(w http.ResponseWriter, urlPath string) {
	name := webFileName(urlPath)
	etag := webETag(name)
	if etag == "" {
		return
	}

	if w.Header().Get(robotsHeader) != "" {
		// Otherwise a cache could keep that header after it is gone from the answer.
		etag = strings.TrimSuffix(etag, `"`) + `-noindex"`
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
