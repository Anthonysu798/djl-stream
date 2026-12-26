package handlers

import "net/http"

// ServeAvatar returns the picture of an account.
func (h *Handlers) ServeAvatar(w http.ResponseWriter, r *http.Request) {
	h.platform.ServeAvatar(w, r)
}

// ServeBanner returns the wide picture of a channel.
func (h *Handlers) ServeBanner(w http.ResponseWriter, r *http.Request) {
	h.platform.ServeBanner(w, r)
}
