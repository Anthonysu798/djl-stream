package moderation

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	"github.com/Anthonysu798/djl-stream/webserver/utils"
)

// Handler bundles the dependencies the moderation handlers need.
type Handler struct {
	chat                  *chat.Service
	chatMessageRepository chatmessagerepository.ChatMessageRepository
	userRepository        userrepository.UserRepository
}

// Deps lists the dependencies of the moderation Handler.
type Deps struct {
	Chat                  *chat.Service
	ChatMessageRepository chatmessagerepository.ChatMessageRepository
	UserRepository        userrepository.UserRepository
}

// New constructs the Handler.
func New(deps Deps) *Handler {
	return &Handler{
		chat:                  deps.Chat,
		chatMessageRepository: deps.ChatMessageRepository,
		userRepository:        deps.UserRepository,
	}
}

// GetUserDetails returns the details of a chat user for moderators.
func (h *Handler) GetUserDetails(w http.ResponseWriter, r *http.Request) {
	type connectedClient struct {
		ConnectedAt  time.Time `json:"connectedAt"`
		UserAgent    string    `json:"userAgent"`
		Geo          string    `json:"geo,omitempty"`
		Id           uint      `json:"id"`
		MessageCount int       `json:"messageCount"`
	}

	type response struct {
		User             *models.UserWithDisabledReason `json:"user"`
		ConnectedClients []connectedClient              `json:"connectedClients"`
		Messages         []events.UserMessageEvent      `json:"messages"`
	}

	pathComponents := strings.Split(r.URL.Path, "/")
	uid := pathComponents[len(pathComponents)-1]

	u := models.UserWithDisabledReasonFrom(h.userRepository.GetUserByID(uid))

	if u == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Moderators are those of the server's own chat. Where else somebody is only
	// concerns the admin.
	c := h.chat.OwnClientsForUser(uid)
	if middleware.UserFromRequest(r) == nil {
		c, _ = h.chat.GetClientsForUser(uid)
	}
	clients := make([]connectedClient, len(c))
	for i, c := range c {
		client := connectedClient{
			Id:           c.Id,
			MessageCount: c.MessageCount,
			UserAgent:    c.UserAgent,
			ConnectedAt:  c.ConnectedAt,
		}
		if c.Geo != nil {
			client.Geo = c.Geo.CountryCode
		}

		clients[i] = client
	}

	messages, err := h.chatMessageRepository.GetMessagesFromUser(uid)
	if err != nil {
		log.Errorln(err)
	}

	res := response{
		User:             u,
		ConnectedClients: clients,
		Messages:         messages,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		utils.InternalErrorHandler(w, err)
	}
}

// GetUserTimeout returns until when a chat user is timed out, without the rest
// of their details.
func (h *Handler) GetUserTimeout(userID string, w http.ResponseWriter) {
	user := h.userRepository.GetUserByID(userID)
	if user == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	utils.WriteResponse(w, struct {
		TimeoutUntil *time.Time `json:"timeoutUntil,omitempty"`
	}{TimeoutUntil: user.ActiveTimeout()})
}

// ExternalGetUserDetails is the externally-authenticated entry point that
// delegates to GetUserDetails.
func (h *Handler) ExternalGetUserDetails(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	h.GetUserDetails(w, r)
}
