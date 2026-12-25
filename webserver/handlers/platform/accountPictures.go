package platform

import (
	"net/http"
	"strings"

	"github.com/Anthonysu798/djl-stream/services/media"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// SetAvatar answers PUT /account/avatar.
func (h *Handler) SetAvatar(w http.ResponseWriter, r *http.Request) {
	h.setPicture(w, r, media.Avatars)
}

// RemoveAvatar answers DELETE /account/avatar.
func (h *Handler) RemoveAvatar(w http.ResponseWriter, r *http.Request) {
	h.removePicture(w, r, media.Avatars)
}

// SetBanner answers PUT /account/banner.
func (h *Handler) SetBanner(w http.ResponseWriter, r *http.Request) {
	h.setPicture(w, r, media.Banners)
}

// RemoveBanner answers DELETE /account/banner.
func (h *Handler) RemoveBanner(w http.ResponseWriter, r *http.Request) {
	h.removePicture(w, r, media.Banners)
}

func (h *Handler) setPicture(w http.ResponseWriter, r *http.Request, kind media.Kind) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	// The body for a banner is the same.
	var request generated.SetAvatarJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	if request.Image == "" {
		writeError(w, http.StatusBadRequest, codeInvalid, "There is no picture.", "image")
		return
	}
	account, err := h.Accounts.SetPicture(r.Context(), account, kind, request.Image)
	h.answerAccount(w, account, err)
}

func (h *Handler) removePicture(w http.ResponseWriter, r *http.Request, kind media.Kind) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	account, err := h.Accounts.SetPicture(r.Context(), account, kind, "")
	h.answerAccount(w, account, err)
}

// ServeAvatar answers /media/avatars/.
func (h *Handler) ServeAvatar(w http.ResponseWriter, r *http.Request) {
	h.Media.Serve(w, r, media.Avatars, strings.TrimPrefix(r.URL.Path, "/media/avatars/"))
}

// ServeBanner answers /media/banners/.
func (h *Handler) ServeBanner(w http.ResponseWriter, r *http.Request) {
	h.Media.Serve(w, r, media.Banners, strings.TrimPrefix(r.URL.Path, "/media/banners/"))
}
