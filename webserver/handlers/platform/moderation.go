package platform

import (
	"net/http"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	peoplePerPage    = 30
	maxPeoplePerPage = 100
)

// GetChannelChatSettings answers GET /channels/{handle}/moderation/settings.
func (h *Handler) GetChannelChatSettings(w http.ResponseWriter, r *http.Request, handle string) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	settings, err := h.Channels.ChatSettings(channel, account.ID)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toChatSettings(settings))
}

// UpdateChannelChatSettings answers PUT /channels/{handle}/moderation/settings.
func (h *Handler) UpdateChannelChatSettings(w http.ResponseWriter, r *http.Request, handle string) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	// What the request leaves out gets its default. Zero would mean something
	// else, such as a chat for followers only.
	wanted := toChatSettings(models.DefaultChatSettings())
	if !decode(w, r, &wanted) {
		return
	}
	settings, err := h.Channels.SetChatSettings(channel.ID, account.ID, fromChatSettings(wanted))
	if err != nil {
		writeChannelError(w, err)
		return
	}
	h.forgetPage(channel)
	h.Chat.RoomChanged(channel.ID)
	writeJSON(w, http.StatusOK, toChatSettings(settings))
}

// GetChannelBans answers GET /channels/{handle}/moderation/bans.
func (h *Handler) GetChannelBans(w http.ResponseWriter, r *http.Request, handle string, params generated.GetChannelBansParams) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	offset, limit := pageOf(params.Offset, params.Limit, peoplePerPage, maxPeoplePerPage)
	people, total, err := h.Channels.Bans(channel.ID, account.ID, offset, limit)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPeople(people, total))
}

// BanFromChannel answers PUT /channels/{handle}/moderation/bans/{username}.
func (h *Handler) BanFromChannel(w http.ResponseWriter, r *http.Request, handle string, username string) {
	var ban generated.BanFromChannelJSONBody
	h.changeMember(w, r, handle, func(channelID, actorID string) (string, error) {
		reason := ""
		if ban.Reason != nil {
			reason = *ban.Reason
		}
		return h.Channels.Ban(channelID, actorID, username, ban.Minutes, reason)
	}, &ban)
}

// UnbanFromChannel answers DELETE /channels/{handle}/moderation/bans/{username}.
func (h *Handler) UnbanFromChannel(w http.ResponseWriter, r *http.Request, handle string, username string) {
	h.changeMember(w, r, handle, func(channelID, actorID string) (string, error) {
		return h.Channels.Unban(channelID, actorID, username)
	}, nil)
}

// GetChannelModerators answers GET /channels/{handle}/moderation/moderators.
func (h *Handler) GetChannelModerators(w http.ResponseWriter, r *http.Request, handle string) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	people, err := h.Channels.Moderators(channel.ID, account.ID)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPeople(people, len(people)))
}

// AddChannelModerator answers PUT /channels/{handle}/moderation/moderators/{username}.
func (h *Handler) AddChannelModerator(w http.ResponseWriter, r *http.Request, handle string, username string) {
	h.changeMember(w, r, handle, func(channelID, actorID string) (string, error) {
		return h.Channels.AddModerator(channelID, actorID, username)
	}, nil)
}

// RemoveChannelModerator answers DELETE /channels/{handle}/moderation/moderators/{username}.
func (h *Handler) RemoveChannelModerator(w http.ResponseWriter, r *http.Request, handle string, username string) {
	h.changeMember(w, r, handle, func(channelID, actorID string) (string, error) {
		return h.Channels.RemoveModerator(channelID, actorID, username)
	}, nil)
}

// changeMember changes what somebody is to a channel and tells its chat. change
// returns the chat user of that person. body is nil for a request without one.
func (h *Handler) changeMember(w http.ResponseWriter, r *http.Request, handle string, change func(channelID, actorID string) (userID string, err error), body any) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	if body != nil && !decode(w, r, body) {
		return
	}
	userID, err := change(channel.ID, account.ID)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	h.Chat.MemberChanged(channel.ID, userID)
	writeDone(w)
}
