package admin

import (
	"encoding/json"
	"net/http"

	"github.com/Anthonysu798/djl-stream/models"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// GetConnectedChatClients returns currently connected clients.
func (a *Admin) GetConnectedChatClients(w http.ResponseWriter, r *http.Request) {
	clients := a.chat.GetClients()
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(clients); err != nil {
		webutils.InternalErrorHandler(w, err)
	}
}

// ExternalGetConnectedChatClients returns currently connected clients.
func (a *Admin) ExternalGetConnectedChatClients(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	a.GetConnectedChatClients(w, r)
}
