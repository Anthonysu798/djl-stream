package transcoder

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
)

// masterPlaylist is the file that lists the outputs. The transcoder is told this
// name too.
const masterPlaylist = "stream.m3u8"

// FileWriterReceiverServiceCallback are to be fired when transcoder responses are written to disk.
type FileWriterReceiverServiceCallback interface {
	SegmentWritten(localFilePath string)
	VariantPlaylistWritten(localFilePath string)
	MasterPlaylistWritten(localFilePath string)
}

// FileWriterReceiverService accepts transcoder responses via HTTP and fires the callbacks.
// It is intended to be the middleman between the transcoder and the storage provider and allows
// the transcoder process to be completely isolated and even run remotely in the future, as long
// as it can send HTTP requests to this service with the results.
type FileWriterReceiverService struct {
	// cfg receives the listener port discovered when the receiver binds
	// (the kernel-assigned ephemeral port). The transcoder later reads
	// the same field when it spins up its ffmpeg child.
	cfg       *config.Config
	callbacks FileWriterReceiverServiceCallback

	// server receives the files. Set by SetupFileWriterReceiverService.
	server   *http.Server
	listener net.Listener

	// onFailure is told when nothing can be received anymore.
	onFailure func(error)

	// updates carries playlists on from one transcoder to the next. updatesMu
	// guards it.
	updatesMu sync.Mutex
	updates   playlistUpdates
}

// NewFileWriterReceiverService constructs an idle receiver. Call
// SetupFileWriterReceiverService to bind the listener. onFailure is called when
// that listener breaks later on.
func NewFileWriterReceiverService(cfg *config.Config, onFailure func(error)) *FileWriterReceiverService {
	return &FileWriterReceiverService{cfg: cfg, onFailure: onFailure}
}

// SetupFileWriterReceiverService will start listening for transcoder responses.
// Close ends that.
func (s *FileWriterReceiverService) SetupFileWriterReceiverService(callbacks FileWriterReceiverServiceCallback) error {
	s.callbacks = callbacks

	s.cfg.InternalHLSListenerKey = rand.Text()
	prefix := "/" + s.cfg.InternalHLSListenerKey
	mux := http.NewServeMux()
	mux.Handle(prefix+"/", http.StripPrefix(prefix, http.HandlerFunc(s.uploadHandler)))

	host := s.cfg.InternalHLSListenerHost
	if host == "" {
		host = "127.0.0.1"
	}
	localListenerAddress := net.JoinHostPort(host, "0")

	listener, err := net.Listen("tcp", localListenerAddress)
	if err != nil {
		return fmt.Errorf("unable to start internal video writing service: %w", err)
	}

	_, listenerPort, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		_ = listener.Close()
		return fmt.Errorf("unable to determine internal video writing service port: %w", err)
	}
	s.cfg.InternalHLSListenerPort = listenerPort
	log.Traceln("Transcoder response service listening on: " + listenerPort)

	// Without a limit on the time, because ffmpeg sends a segment while it is
	// made.
	s.server = &http.Server{Handler: mux} //nolint:gosec
	s.listener = listener
	go func(server *http.Server) {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			s.onFailure(err)
		}
	}(s.server)
	return nil
}

// Close stops listening and ends the connections of the transcoder.
func (s *FileWriterReceiverService) Close() {
	if s.server != nil {
		_ = s.server.Close()
		// The server only knows it once it has begun to serve.
		_ = s.listener.Close()
	}
}

func (s *FileWriterReceiverService) uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	relativePath, writePath, err := safeHLSUploadTarget(s.cfg.HLSDirectory, r.URL.EscapedPath())
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	root, err := os.OpenRoot(s.cfg.HLSDirectory)
	if err != nil {
		returnError(err, w)
		return
	}
	defer root.Close()

	written := true
	if isVariantPlaylist(relativePath) {
		written, err = s.writeVariantPlaylist(root, relativePath, r.Body)
	} else {
		err = writeUpload(root, relativePath, r.Body)
	}
	if err != nil {
		returnError(err, w)
		return
	}

	if written {
		s.fileWritten(relativePath, writePath)
	}
	w.WriteHeader(http.StatusOK)
}

func writeUpload(root *os.Root, relativePath string, body io.Reader) error {
	f, err := root.Create(relativePath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, body)
	return err
}

func (s *FileWriterReceiverService) fileWritten(relativePath, path string) {
	if relativePath == masterPlaylist {
		s.callbacks.MasterPlaylistWritten(path)
	} else if strings.HasSuffix(path, ".ts") {
		s.callbacks.SegmentWritten(path)
	} else if strings.HasSuffix(path, ".m3u8") {
		s.callbacks.VariantPlaylistWritten(path)
	}
}

func safeHLSUploadTarget(baseDir string, escapedRequestPath string) (string, string, error) {
	relativePath, err := safeHLSUploadRelativePath(escapedRequestPath)
	if err != nil {
		return "", "", err
	}

	// The path that is checked is the one that is used, in the form of this system.
	localPath := filepath.FromSlash(relativePath)
	if !filepath.IsLocal(localPath) {
		return "", "", errors.New("invalid HLS upload path")
	}

	return relativePath, filepath.Join(baseDir, localPath), nil
}

func safeHLSUploadRelativePath(escapedRequestPath string) (string, error) {
	requestPath, err := url.PathUnescape(escapedRequestPath)
	if err != nil {
		return "", errors.New("invalid HLS upload path")
	}

	relativePath, ok := strings.CutPrefix(requestPath, "/")
	if !ok || relativePath == "" || strings.HasPrefix(relativePath, "/") || strings.Contains(relativePath, `\`) {
		return "", errors.New("invalid HLS upload path")
	}

	for _, segment := range strings.Split(relativePath, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", errors.New("invalid HLS upload path")
		}
	}

	return path.Clean(relativePath), nil
}

func returnError(err error, w http.ResponseWriter) {
	log.Debugln(err)
	http.Error(w, http.StatusText(http.StatusInternalServerError)+": "+err.Error(), http.StatusInternalServerError)
}
