package media

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Pictures of 24 by 16 pixels, made with cwebp and webpmux.
const (
	webpAlpha    = "UklGRmQAAABXRUJQVlA4WAoAAAAQAAAAFwAADwAAQUxQSAoAAAABB1DAiAhERP8DVlA4IDQAAAAQAwCdASoYABAAPtFUo0uoJKMhsAgBABoJQBdl0AAQNgAA/hMfXzLOF/P7UwSRmCZnAAAA"
	webpLossless = "UklGRkwAAABXRUJQVlA4TEAAAAAvF8ADAH8AEIT/cQsT8ff/+U+WAVVk21BBBRVUUEEFFVRQQQUVVFBBBRX8bYaI/ufn4+Xh5uLkYGdjZWFmYmQg"
	webpExif     = "UklGRo4AAABXRUJQVlA4WAoAAAAIAAAAFwAADwAAVlA4IFIAAACwAwCdASoYABAAPtFWo0u/pKMhsAgD8BoJbDuAGMeQdwf4AB7UYAD+7ts/z2h8AMiCd/cUScadZ/8lkh+9eSn0cvjXrhdI3p8S6ThAB2yUKoAARVhJRhYAAABFeGlmAABJSSoAc2VjcmV0LXBsYWNl"
	webpAnimated = "UklGRvwAAABXRUJQVlA4WAoAAAASAAAAFwAADwAAQU5JTQYAAAD/////AABBTk1GagAAAAAAAAAAABcAAA8AAGQAAABWUDggUgAAALADAJ0BKhgAEAA+0VajS7+koyGwCAPwGglsO4AYx5B3B/gAHtRgAP7u2z/PaHwAyIJ39xRJxp1n/yWSH715KfRy+NeuF0jenxLpOEAHbJQqgABBTk1GXgAAAAAAAAAAABcAAA8AAGQAAABBTFBICgAAAAEHUMCICERE/wNWUDggNAAAABADAJ0BKhgAEAA+0VSjS6gkoyGwCAEAGglAF2XQABA2AAD+Ex9fMs4X8/tTBJGYJmcAAAA="
)

const secretPlace = "secret-place"

func dataURL(kind string, data []byte) string {
	return "data:image/" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func picture(width, height int) *image.NRGBA {
	result := image.NewNRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		result.Set(x, x%height, color.NRGBA{R: uint8(x), G: 90, B: 200, A: 255})
	}
	return result
}

func encoded(t *testing.T, encode func(*bytes.Buffer) error) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := encode(&buffer); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func pngOf(t *testing.T, width, height int) []byte {
	return encoded(t, func(b *bytes.Buffer) error { return png.Encode(b, picture(width, height)) })
}

// pngThatClaims is a small file that says it is a picture of another size.
func pngThatClaims(t *testing.T, width, height uint32) []byte {
	file := pngOf(t, 24, 16)
	binary.BigEndian.PutUint32(file[16:], width)
	binary.BigEndian.PutUint32(file[20:], height)
	binary.BigEndian.PutUint32(file[29:], crc32.ChecksumIEEE(file[12:29]))
	return file
}

// jpegWithPlace is a photo with an EXIF part, as a phone makes it.
func jpegWithPlace(t *testing.T) []byte {
	photo := encoded(t, func(b *bytes.Buffer) error { return jpeg.Encode(b, picture(24, 16), nil) })
	exif := "Exif\x00\x00" + secretPlace
	segment := append([]byte{0xff, 0xe1, 0, byte(len(exif) + 2)}, exif...)
	return append(append(append([]byte{}, photo[:2]...), segment...), photo[2:]...)
}

func request(s *Service, method, file string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.Serve(w, httptest.NewRequest(method, "/media/avatars/x", nil), Avatars, file)
	return w
}

func TestSavedPicturesAreServedWithoutWhatTheyCarried(t *testing.T) {
	s := New(Deps{Directory: t.TempDir()})
	for name, test := range map[string]struct{ url, contentType string }{
		"png":           {dataURL("png", pngOf(t, 24, 16)), "image/png"},
		"jpeg":          {dataURL("jpeg", jpegWithPlace(t)), "image/jpeg"},
		"webp lossless": {"data:image/webp;base64," + webpLossless, "image/jpeg"},
		"webp exif":     {"data:image/webp;base64," + webpExif, "image/jpeg"},
		// A JPEG can't be looked through.
		"webp alpha": {"data:image/webp;base64," + webpAlpha, "image/png"},
		// The bytes decide, not the sender.
		"png by another name": {dataURL("webp", pngOf(t, 24, 16)), "image/png"},
	} {
		t.Run(name, func(t *testing.T) {
			file, err := s.Save(t.Context(), Avatars, test.url)
			if err != nil {
				t.Fatal(err)
			}
			w := request(s, http.MethodGet, file)
			if w.Code != http.StatusOK || w.Header().Get("Content-Type") != test.contentType {
				t.Fatalf("got %d %s", w.Code, w.Header().Get("Content-Type"))
			}
			if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Cache-Control") != "public, max-age=3600" || w.Header().Get("X-Robots-Tag") != "noindex" {
				t.Errorf("headers %v", w.Header())
			}
			if bytes.Contains(w.Body.Bytes(), []byte(secretPlace)) {
				t.Error("the picture still says where it was taken")
			}
			stored, _, err := image.Decode(w.Body)
			if err != nil || stored.Bounds().Dx() != 24 || stored.Bounds().Dy() != 16 {
				t.Fatalf("the stored picture is %v, %v", stored, err)
			}
			if name == "webp alpha" {
				if _, _, _, alpha := stored.At(12, 8).RGBA(); alpha < 0x7000 || alpha > 0x9000 {
					t.Errorf("half transparent became %x", alpha)
				}
			}

			s.Remove(Avatars, file)
			if w := request(s, http.MethodGet, file); w.Code != http.StatusNotFound {
				t.Errorf("a removed picture answers %d", w.Code)
			}
		})
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	s := New(Deps{Directory: t.TempDir()})
	broken := pngOf(t, 24, 16)
	// Says it is small, and has a larger picture inside.
	mismatched, _ := base64.StdEncoding.DecodeString(webpAlpha)
	mismatched[24] = 1
	huge, _ := base64.StdEncoding.DecodeString(webpAlpha)
	copy(huge[24:], []byte{0xff, 0x3f, 0, 0xff, 0x3f, 0})
	// Claims a chunk that goes on after the end of the file.
	overlong, _ := base64.StdEncoding.DecodeString(webpLossless)
	overlong[16] = 0xff

	for name, test := range map[string]struct {
		url  string
		want error
	}{
		"nothing":           {"", ErrNotValid},
		"text":              {"hello", ErrNotValid},
		"no data":           {"data:image/png;base64,", ErrNotValid},
		"no base64":         {"data:image/png;base64,###", ErrNotValid},
		"svg":               {"data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=", ErrNotValid},
		"html called png":   {dataURL("png", []byte("<script>alert(1)</script>")), ErrNotValid},
		"gif":               {dataURL("png", encoded(t, func(b *bytes.Buffer) error { return gif.Encode(b, picture(24, 16), nil) })), ErrNotValid},
		"half a png":        {dataURL("png", broken[:len(broken)/2]), ErrNotValid},
		"animated webp":     {"data:image/webp;base64," + webpAnimated, ErrNotValid},
		"overlong webp":     {dataURL("webp", overlong), ErrNotValid},
		"mismatched webp":   {dataURL("webp", mismatched), ErrNotValid},
		"huge webp":         {dataURL("webp", huge), ErrTooWide},
		"half a webp":       {dataURL("webp", overlong[:40]), ErrNotValid},
		"webp without data": {dataURL("webp", []byte("RIFF\x04\x00\x00\x00WEBP")), ErrNotValid},
		"too large":         {dataURL("png", make([]byte, maxBytes+1)), ErrTooLarge},
		"too wide":          {dataURL("png", pngThatClaims(t, maxSide+1, 1)), ErrTooWide},
		"too many pixels":   {dataURL("png", pngThatClaims(t, 4000, 2100)), ErrTooWide},
	} {
		if file, err := s.Save(t.Context(), Banners, test.url); !errors.Is(err, test.want) {
			t.Errorf("%s: saved as %q, %v", name, file, err)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(s.directory, "banners")); len(entries) > 0 {
		t.Errorf("%d refused files were stored", len(entries))
	}
}

func TestOnlyPicturesOfTheKindAreServed(t *testing.T) {
	directory := t.TempDir()
	s := New(Deps{Directory: filepath.Join(directory, "media")})
	file, err := s.Save(t.Context(), Banners, dataURL("png", pngOf(t, 24, 16)))
	if err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(directory, "djl-stream.db")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"", ".", "..", "/", "../banners/" + file, "../../djl-stream.db", file + "/", strings.ToUpper(file), file + "\x00.png", "%2e%2e/djl-stream.db", file} {
		if w := request(s, http.MethodGet, name); w.Code != http.StatusNotFound {
			t.Errorf("%q answers %d", name, w.Code)
		}
		s.Remove(Avatars, name)
	}
	if _, err := os.Stat(secret); err != nil {
		t.Error("a file outside was deleted")
	}

	w := httptest.NewRecorder()
	s.Serve(w, httptest.NewRequest(http.MethodPost, "/", nil), Banners, file)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST answers %d", w.Code)
	}
}

func TestFewPicturesAreDecodedAtOnce(t *testing.T) {
	s := New(Deps{Directory: t.TempDir()})
	for range decodedAtOnce {
		s.decoding <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := s.Save(ctx, Avatars, dataURL("png", pngOf(t, 24, 16))); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("one more was decoded: %v", err)
	}
	<-s.decoding
	if _, err := s.Save(t.Context(), Avatars, dataURL("png", pngOf(t, 24, 16))); err != nil || len(s.decoding) != decodedAtOnce-1 {
		t.Errorf("with room again: %v, %d places taken", err, len(s.decoding))
	}
}

func TestHiddenPicturesAreNotServed(t *testing.T) {
	s := New(Deps{Directory: t.TempDir()})
	file, err := s.Save(t.Context(), Avatars, dataURL("png", pngOf(t, 4, 4)))
	if err != nil {
		t.Fatal(err)
	}
	expect := func(what string, want int) {
		t.Helper()
		if got := request(s, http.MethodGet, file).Code; got != want {
			t.Errorf("%s: status %d, not %d", what, got, want)
		}
	}
	expect("a picture", http.StatusOK)
	s.Hide(Avatars, file)
	s.Hide(Avatars, file)
	expect("a hidden picture", http.StatusNotFound)
	if got := request(s, http.MethodGet, file+hiddenSuffix).Code; got != http.StatusNotFound {
		t.Errorf("the hidden file has an address: %d", got)
	}
	s.Show(Avatars, file)
	expect("a picture that is back", http.StatusOK)

	s.Hide(Avatars, file)
	s.Remove(Avatars, file)
	s.Show(Avatars, file)
	expect("a deleted picture", http.StatusNotFound)
	// Nothing outside of the folder.
	s.Hide(Avatars, "../../secret")
}
