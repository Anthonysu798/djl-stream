package platform

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

const (
	// maxHiddenMessages is more than a moderator sees at once.
	maxHiddenMessages  = 200
	maxMessageIDLength = 64
)

// GetChannelChat answers GET /channels/{handle}/chat.
func (h *Handler) GetChannelChat(w http.ResponseWriter, r *http.Request, handle string) {
	if strings.EqualFold(handle, models.MainChannelHandle) {
		h.getOwnChat(w)
		return
	}

	channel, err := h.Channels.ChannelByHandle(handle)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	messages, err := h.Chat.ChannelHistory(channel.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

// getOwnChat answers with the server's own chat, as GET /chat does.
func (h *Handler) getOwnChat(w http.ResponseWriter) {
	if h.ConfigRepository.GetChatDisabled() {
		writeError(w, http.StatusNotFound, codeNotFound, "This channel has no chat.", "")
		return
	}
	messages := h.ChatMessageRepository.GetChatHistory()
	if messages == nil {
		writeInternalError(w, fmt.Errorf("unable to read the chat"))
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

// HideChannelMessages answers POST /channels/{handle}/moderation/messages.
func (h *Handler) HideChannelMessages(w http.ResponseWriter, r *http.Request, handle string) {
	account, channel, ok := h.accountAndChannel(w, r, handle)
	if !ok {
		return
	}
	member, err := h.Channels.ChatMember(channel.ID, account.UserID)
	if err != nil {
		writeChannelError(w, err)
		return
	}
	if member.Suspended || (member.Role != models.ChatRoleOwner && member.Role != models.ChatRoleModerator) {
		writeError(w, http.StatusForbidden, codeForbidden, "You are not allowed to do this.", "")
		return
	}

	var request generated.HideChannelMessagesJSONRequestBody
	if !decode(w, r, &request) {
		return
	}
	isTooLong := func(id string) bool { return id == "" || len(id) > maxMessageIDLength }
	if len(request.Ids) == 0 || len(request.Ids) > maxHiddenMessages || slices.ContainsFunc(request.Ids, isTooLong) {
		writeError(w, http.StatusBadRequest, codeInvalid, fmt.Sprintf("There have to be 1 to %d messages.", maxHiddenMessages), "ids")
		return
	}

	if err := h.Chat.HideChannelMessages(channel.ID, request.Ids, request.Visible); err != nil {
		writeInternalError(w, err)
		return
	}
	writeDone(w)
}
