package handlers

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/andybalholm/brotli"
)

const (
	// brotliQuality is what still takes only milliseconds for a file.
	brotliQuality = 5

	// minCompressedSize is less than what the headers of an answer take.
	minCompressedSize = 200
)

// compressedWebTypes are the files of the web app that get smaller.
const compressedWebTypes = ".css .html .js .json .svg .txt .xml"

type compressedWebKey struct{ name, encoding string }

// compressedWebFiles holds the files of the web app that somebody asked for, by
// name and encoding. A page takes some seventy of them, and compressing those
// again for each visitor would keep the processor from the live video. There are
// only as many as were built into this program, so it can't grow without end.
var compressedWebFiles sync.Map

// compressedWebFile returns an embedded file with an encoding, or nil when that
// makes no sense for it. Only the first visitor waits until it is compressed.
func compressedWebFile(name, encoding string) []byte {
	if extension := path.Ext(name); extension == "" || !slices.Contains(strings.Fields(compressedWebTypes), extension) {
		return nil
	}
	key := compressedWebKey{name, encoding}
	kept, found := compressedWebFiles.Load(key)
	if !found {
		// Nothing is kept for a name that is made up.
		if info, err := fs.Stat(webFiles, name); err != nil || info.IsDir() || info.Size() < minCompressedSize {
			return nil
		}
		kept, _ = compressedWebFiles.LoadOrStore(key, sync.OnceValue(func() []byte { return compressWebFile(name, encoding) }))
	}
	return kept.(func() []byte)()
}

func compressWebFile(name, encoding string) []byte {
	data, err := fs.ReadFile(webFiles, name)
	if err != nil {
		return nil
	}

	var compressed bytes.Buffer
	var writer io.WriteCloser = gzip.NewWriter(&compressed)
	if encoding == "br" {
		writer = brotli.NewWriterLevel(&compressed, brotliQuality)
	}
	if _, err := writer.Write(data); err != nil {
		return nil
	}
	if err := writer.Close(); err != nil || compressed.Len() >= len(data) {
		return nil
	}
	return bytes.Clone(compressed.Bytes())
}

// serveCompressedWebFile answers with the compressed copy of an embedded file. It
// reports false, and leaves the answer alone, when the visitor can't have one.
// The headers for caching have to be set already.
func serveCompressedWebFile(w http.ResponseWriter, r *http.Request, name string, status int) bool {
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || r.Header.Get("Range") != "" {
		return false
	}
	encoding := acceptedWebEncoding(r)
	if encoding == "" {
		return false
	}
	// Systems differ in the types they know. The file server looks into the file.
	contentType := mime.TypeByExtension(path.Ext(name))
	data := compressedWebFile(name, encoding)
	if contentType == "" || data == nil {
		return false
	}

	header := w.Header()
	header.Set("Content-Type", contentType)
	if header.Get("Vary") == "" {
		header.Set("Vary", "Accept-Encoding")
	}
	header.Set("Content-Encoding", encoding)
	if status == http.StatusOK {
		// It knows when the visitor has the file already.
		http.ServeContent(&compressedWebWriter{ResponseWriter: w, size: len(data)}, r, "", time.Time{}, bytes.NewReader(data))
		return true
	}
	header.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data) //nolint:gosec // G705: a file of our own
	}
	return true
}

// compressedWebWriter corrects what http.ServeContent says about a compressed
// file. A range of it would be of no use to anybody.
type compressedWebWriter struct {
	http.ResponseWriter
	size int
}

func (w *compressedWebWriter) WriteHeader(status int) {
	header := w.Header()
	header.Del("Accept-Ranges")
	if status == http.StatusOK {
		header.Set("Content-Length", strconv.Itoa(w.size))
	} else {
		header.Del("Content-Encoding")
	}
	w.ResponseWriter.WriteHeader(status)
}

// acceptedWebEncoding returns the encoding that a visitor likes best, or nothing.
func acceptedWebEncoding(r *http.Request) string {
	weights := map[string]float64{}
	for _, value := range r.Header.Values("Accept-Encoding") {
		for entry := range strings.SplitSeq(value, ",") {
			name, parameters, _ := strings.Cut(entry, ";")
			weights[strings.ToLower(strings.TrimSpace(name))] = qualityOf(parameters)
		}
	}
	if weights["gzip"] > weights["br"] {
		return "gzip"
	}
	if weights["br"] > 0 {
		return "br"
	}
	return ""
}

// qualityOf returns the q among the parameters of an entry in an Accept header.
func qualityOf(parameters string) float64 {
	for parameter := range strings.SplitSeq(parameters, ";") {
		name, value, _ := strings.Cut(parameter, "=")
		if !strings.EqualFold(strings.TrimSpace(name), "q") {
			continue
		}
		weight, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return 0
		}
		return weight
	}
	return 1
}
