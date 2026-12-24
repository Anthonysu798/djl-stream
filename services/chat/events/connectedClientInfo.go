package events

import (
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

// ConnectedClientInfo represents the information about a connected client.
type ConnectedClientInfo struct {
	User *models.User `json:"user"`
	// TimeoutUntil is when the user may write again, while they are timed out.
	TimeoutUntil *time.Time `json:"timeoutUntil,omitempty"`
	Event
}
