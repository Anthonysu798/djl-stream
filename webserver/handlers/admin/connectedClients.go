package admin

import (
	"encoding/json"
	"net/http"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// GetConnectedChatClients returns currently connected clients.
func (a *Admin) GetConnectedChatClients(w http.ResponseWriter, r *http.Request) {
	type connectedClient struct {
		*chat.Client
		// Takes the place of the client's own, which leaves out what is for
		// moderation only.
		User *models.UserWithDisabledReason `json:"user"`
	}

	connected := a.chat.GetClients()
	users := make([]*models.User, 0, len(connected))
	for _, client := range connected {
		users = append(users, client.User)
	}
	clients := make([]connectedClient, 0, len(connected))
	for i, user := range a.withModerationDetails(users) {
		clients = append(clients, connectedClient{Client: connected[i], User: user})
	}
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(clients); err != nil {
		webutils.InternalErrorHandler(w, err)
	}
}

// ExternalGetConnectedChatClients returns currently connected clients.
func (a *Admin) ExternalGetConnectedChatClients(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	a.GetConnectedChatClients(w, r)
}
