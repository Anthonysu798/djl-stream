package handlers

import (
	"encoding/json"
	"net/http"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	browsernotifications "github.com/Anthonysu798/djl-stream/notifications/browser"
	notificationsrepo "github.com/Anthonysu798/djl-stream/persistence/notificationsrepository"
	"github.com/Anthonysu798/djl-stream/utils"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// RegisterForLiveNotifications will register a channel + destination to be
// notified when a stream goes live.
func (h *Handlers) RegisterForLiveNotifications(u models.User, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webutils.WriteSimpleResponse(w, false, r.Method+" not supported")
		return
	}

	type request struct {
		// Channel is the notification channel (browser, sms, etc)
		Channel string `json:"channel"`
		// Destination is the target of the notification in the above channel.
		Destination string `json:"destination"`
	}

	decoder := json.NewDecoder(r.Body)
	var req request
	if err := decoder.Decode(&req); err != nil {
		log.Errorln(err)
		webutils.WriteSimpleResponse(w, false, "unable to register for notifications")
		return
	}

	// Make sure the requested channel is one we want to handle.
	validTypes := []string{notificationsrepo.BrowserPushNotification}
	_, validChannel := utils.FindInSlice(validTypes, req.Channel)
	if !validChannel {
		webutils.WriteSimpleResponse(w, false, "invalid notification channel: "+req.Channel)
		return
	}

	if _, err := browsernotifications.ParseAndValidateSubscription(req.Destination); err != nil {
		log.Debugln(err)
		webutils.WriteSimpleResponse(w, false, "invalid browser notification destination")
		return
	}

	// The gate let the visitor in when the request began. By the end of it, the
	// link they came with can be gone, so look again, and keep what was seen.
	access := h.privateStream.Access()
	if !access.Admits(r) || r.Context().Err() != nil {
		http.Error(w, "This stream is private.", http.StatusUnauthorized)
		return
	}

	if err := h.notificationsRepository.AddNotification(req.Channel, req.Destination, access.SessionOf(r)); err != nil {
		log.Errorln(err)
		webutils.WriteSimpleResponse(w, false, "unable to save notification")
		return
	}
}
