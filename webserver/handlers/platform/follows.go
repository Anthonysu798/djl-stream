package platform

import (
	"net/http"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// GetFollowedChannels answers GET /account/following.
func (h *Handler) GetFollowedChannels(w http.ResponseWriter, r *http.Request) {
	account := h.requireAccount(w, r)
	if account == nil {
		return
	}
	listings, total, err := h.Channels.Followed(account.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, generated.ChannelList{Channels: h.toCards(listings), Total: total})
}

// FollowChannel answers POST /channels/{handle}/follow.
func (h *Handler) FollowChannel(w http.ResponseWriter, r *http.Request, handle string) {
	// Or a script could make a channel look popular with any number of accounts.
	if account, _ := h.Accounts.Authenticate(r); account != nil && !h.Accounts.EmailVerified(account) {
		writeError(w, http.StatusForbidden, codeEmailUnverified, "Confirm your email address before you follow somebody.", "")
		return
	}
	h.changeFollow(w, r, handle, h.Channels.Follow)
}

// UnfollowChannel answers DELETE /channels/{handle}/follow.
func (h *Handler) UnfollowChannel(w http.ResponseWriter, r *http.Request, handle string) {
	h.changeFollow(w, r, handle, h.Channels.Unfollow)
}

func (h *Handler) changeFollow(w http.ResponseWriter, r *http.Request, handle string, change func(accountID string, channel *models.Channel) error) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	if err := change(account.ID, channel); err != nil {
		writeChannelError(w, err)
		return
	}
	// The chat may be for followers only.
	h.Chat.MemberChanged(channel.ID, account.UserID)

	viewer, err := h.viewerOf(channel.ID, account.ID)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewer)
}
