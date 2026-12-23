package events

import "github.com/Anthonysu798/djl-stream/models"

// ConnectedClientInfo represents the information about a connected client.
type ConnectedClientInfo struct {
	User *models.User `json:"user"`
	Event
}
