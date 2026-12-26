package platform

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// WatchChannel answers POST /channels/{handle}/watch.
func (h *Handler) WatchChannel(w http.ResponseWriter, r *http.Request, handle string) {
	var answer struct {
		Viewers int `json:"viewers"`
	}

	if strings.EqualFold(handle, models.MainChannelHandle) {
		// The same as for people who only load the video.
		viewer := models.GenerateViewerFromRequest(r)
		h.Stream.SetViewerActive(&viewer)
		// Not from the status, as the operator can hide the number.
		if own := h.ownChannel(); own.Live != nil {
			answer.Viewers = own.Live.Viewers
		}
		writeJSON(w, http.StatusOK, answer)
		return
	}

	channel, err := h.Channels.ChannelByHandle(handle)
	if errors.Is(err, models.ErrChannelNotFound) || (err == nil && channel.Suspended) {
		writeError(w, http.StatusNotFound, codeNotFound, "There is no such channel.", "")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}

	// Without a confirmed address anybody can have any number of accounts, so
	// they count as guests.
	accountID := ""
	if account, _ := h.Accounts.Authenticate(r); account != nil && h.Accounts.EmailVerified(account) {
		accountID = account.ID
	}
	answer.Viewers = h.Broadcasts.Watch(r, channel.ID, accountID)
	writeJSON(w, http.StatusOK, answer)
}

// GetCreatorStatus answers GET /creator/status.
func (h *Handler) GetCreatorStatus(w http.ResponseWriter, r *http.Request) {
	channel := h.requireOwnChannel(w, r)
	if channel == nil {
		return
	}
	listing, err := h.Channels.Describe(channel)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, creatorStatus(h.Broadcasts.Status(channel.ID), listing.Followers, h.streamServerURL(r)))
}

func creatorStatus(status broadcasts.Status, followers int, serverURL string) generated.CreatorStatus {
	answer := generated.CreatorStatus{FollowerCount: followers, ServerUrl: serverURL}
	if live := status.Live; live != nil {
		answer.IsLive = true
		answer.Reconnecting = live.Reconnecting
		startedAt := live.StartedAt.UTC()
		answer.StartedAt = &startedAt
		answer.Viewers = live.Viewers
		answer.PeakViewers = live.PeakViewers
	}
	if video := status.Video; video != nil {
		answer.Video = &generated.CreatorVideo{
			AudioBitrate: video.AudioBitrate,
			AudioCodec:   video.AudioCodec,
			Encoder:      video.Encoder,
			Framerate:    video.VideoFramerate,
			Height:       video.Height,
			VideoBitrate: video.VideoBitrate,
			VideoCodec:   video.VideoCodec,
			Width:        video.Width,
		}
	}
	if status.Refused != "" {
		refused := generated.CreatorStatusRefused(status.Refused)
		answer.Refused = &refused
	}
	return answer
}

// EndCreatorStream answers POST /creator/stream/end.
func (h *Handler) EndCreatorStream(w http.ResponseWriter, r *http.Request) {
	channel := h.requireOwnChannel(w, r)
	if channel == nil {
		return
	}
	if !h.Broadcasts.End(channel.ID) {
		writeError(w, http.StatusConflict, "not_live", "There is no stream to end.", "")
		return
	}
	writeDone(w)
}

// requireOwnChannel returns the channel of who sent the request, or answers it
// and returns nil.
func (h *Handler) requireOwnChannel(w http.ResponseWriter, r *http.Request) *models.Channel {
	account := h.requireAccount(w, r)
	if account == nil {
		return nil
	}
	channel, err := h.Channels.ChannelByAccountID(account.ID)
	if err != nil {
		writeInternalError(w, err)
		return nil
	}
	return channel
}
