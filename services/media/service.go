// Package media keeps the pictures that people upload for their account.
package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	log "github.com/sirupsen/logrus"
	// Teaches the image package to read WebP.
	_ "golang.org/x/image/webp"
)

// Kind is what a picture is for. It is a folder and a part of the address.
type Kind string

// The kinds of pictures.
const (
	Avatars Kind = "avatars"
	Banners Kind = "banners"
)

const (
	// maxBytes is how large a picture can be when it arrives.
	maxBytes = 200 << 10
	// maxSide and maxPixels keep a small file from taking a lot of memory once
	// it is decoded.
	maxSide   = 4096
	maxPixels = 8_000_000

	// decodedAtOnce bounds the memory and processing power that pictures take.
	decodedAtOnce = 2

	jpegQuality = 88

	nameBytes = 16

	// hiddenSuffix is at the end of the name of a file that is not served.
	hiddenSuffix = ".hidden"

	// maxAge is how long browsers and proxies may answer for a picture without
	// asking. Its content never changes, but it can be taken down.
	maxAge = "3600"
)

// Reasons for refusing a picture.
var (
	ErrTooLarge = errors.New("the picture is larger than 200 KB")
	ErrNotValid = errors.New("this is not a PNG, JPEG or WebP picture")
	ErrTooWide  = errors.New("the picture has too many pixels")
)

var contentTypes = map[string]string{
	".png": "image/png",
	".jpg": "image/jpeg",
}

// fileName is the form of every name that this package makes. Nothing else is
// opened or deleted.
var fileName = regexp.MustCompile(`^[0-9a-f]{32}\.(png|jpg)$`)

// Deps are what the service needs.
type Deps struct {
	// Directory is where the pictures are kept, in a folder for each kind.
	Directory string
}

// Service keeps pictures.
type Service struct {
	directory string
	decoding  chan struct{}
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{directory: deps.Directory, decoding: make(chan struct{}, decodedAtOnce)}
}

// Save stores the picture in a data URL and returns its file name.
//
// What is stored is not what arrived, but the picture drawn again. That leaves
// out where a photo was taken, and whatever else a file can carry.
func (s *Service) Save(ctx context.Context, kind Kind, dataURL string) (string, error) {
	data, err := decodeDataURL(dataURL)
	if err != nil {
		return "", err
	}
	clean, extension, err := s.redraw(ctx, data)
	if err != nil {
		return "", err
	}

	name := make([]byte, nameBytes)
	if _, err := rand.Read(name); err != nil {
		return "", err
	}
	file := hex.EncodeToString(name) + extension
	directory := filepath.Join(s.directory, string(kind))
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", err
	}
	return file, os.WriteFile(filepath.Join(directory, file), clean, 0o600)
}

// Remove deletes a picture. An empty name is no picture.
func (s *Service) Remove(kind Kind, file string) {
	if !fileName.MatchString(file) {
		return
	}
	for _, name := range []string{file, file + hiddenSuffix} {
		if err := os.Remove(filepath.Join(s.directory, string(kind), name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Errorln("unable to delete a picture:", err)
		}
	}
}

// Hide makes the address of a picture stop answering, until Show. It is fine if it
// is hidden already.
func (s *Service) Hide(kind Kind, file string) {
	s.rename(kind, file, file, file+hiddenSuffix)
}

// Show takes back Hide.
func (s *Service) Show(kind Kind, file string) {
	s.rename(kind, file, file+hiddenSuffix, file)
}

func (s *Service) rename(kind Kind, file, from, to string) {
	if !fileName.MatchString(file) {
		return
	}
	directory := filepath.Join(s.directory, string(kind))
	if err := os.Rename(filepath.Join(directory, from), filepath.Join(directory, to)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Errorln("unable to hide or show a picture:", err)
	}
}

// Serve answers a request for a picture.
func (s *Service) Serve(w http.ResponseWriter, r *http.Request, kind Kind, file string) {
	if !fileName.MatchString(file) {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	picture, err := os.Open(filepath.Join(s.directory, string(kind), file)) //nolint:gosec // the name was checked above
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer picture.Close()
	info, err := picture.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", contentTypes[filepath.Ext(file)])
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Whether search engines may show the channel is up to its owner, and finding
	// the owner takes a query for each picture. Nobody needs these in a search for
	// pictures.
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cache-Control", "public, max-age="+maxAge)
	http.ServeContent(w, r, "", info.ModTime(), picture)
}

func decodeDataURL(dataURL string) ([]byte, error) {
	header, encoded, found := strings.Cut(dataURL, ",")
	switch header {
	case "data:image/png;base64", "data:image/jpeg;base64", "data:image/webp;base64":
	default:
		return nil, ErrNotValid
	}
	if !found {
		return nil, ErrNotValid
	}
	if base64.StdEncoding.DecodedLen(len(encoded)) > maxBytes+2 {
		return nil, ErrTooLarge
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrNotValid
	}
	if len(data) > maxBytes {
		return nil, ErrTooLarge
	}
	return data, nil
}

// redraw waits until few enough pictures are decoded, and draws this one again.
func (s *Service) redraw(ctx context.Context, data []byte) (picture []byte, extension string, err error) {
	select {
	case s.decoding <- struct{}{}:
		defer func() { <-s.decoding }()
	case <-ctx.Done():
		return nil, "", ctx.Err()
	}
	return redrawPicture(data)
}

// redrawPicture returns the picture as a new file. The type follows from the
// bytes and not from what the sender called it. WebP becomes a JPEG, or a PNG
// when one can look through it.
func redrawPicture(data []byte) (redrawn []byte, extension string, err error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg" && format != "webp") {
		return nil, "", ErrNotValid
	}
	if err := checkSize(config.Width, config.Height); err != nil {
		return nil, "", err
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", ErrNotValid
	}

	var encoded bytes.Buffer
	if format == "jpeg" || (format == "webp" && isOpaque(picture)) {
		err = jpeg.Encode(&encoded, picture, &jpeg.Options{Quality: jpegQuality})
		return encoded.Bytes(), ".jpg", err
	}
	err = png.Encode(&encoded, inEightBits(picture))
	return encoded.Bytes(), ".png", err
}

func isOpaque(picture image.Image) bool {
	known, ok := picture.(interface{ Opaque() bool })
	return ok && known.Opaque()
}

// inEightBits returns a picture that takes no more than 4 bytes for a pixel.
func inEightBits(picture image.Image) image.Image {
	switch picture.(type) {
	case *image.NRGBA64, *image.RGBA64, *image.Gray16, *image.NYCbCrA:
		small := image.NewNRGBA(picture.Bounds())
		draw.Draw(small, small.Bounds(), picture, picture.Bounds().Min, draw.Src)
		return small
	}
	return picture
}

func checkSize(width, height int) error {
	if width < 1 || height < 1 {
		return ErrNotValid
	}
	if width > maxSide || height > maxSide || width*height > maxPixels {
		return ErrTooWide
	}
	return nil
}
