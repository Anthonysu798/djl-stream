package admin

import (
	"encoding/json"
	"errors"
	"net/http"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// SetPrivateStream makes the stream private or public, or changes the password.
func (a *Admin) SetPrivateStream(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	var request generated.SetPrivateStreamJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		webutils.WriteSimpleResponse(w, false, "The request could not be read.")
		return
	}

	wasPrivate := a.privateStream.Enabled()
	err := a.privateStream.Update(privatestream.Change{
		Enabled:       request.Value.Enabled,
		Password:      request.Value.Password,
		ShowLiveState: request.Value.ShowLiveState,
	})
	if err == nil && !wasPrivate && a.privateStream.Enabled() {
		a.leaveFeaturedStreams()
	}
	a.answerPrivateStream(w, err)
}

// leaveFeaturedStreams tells the servers that feature this one that it is no
// longer live there. From now on they hear nothing until the stream is public.
func (a *Admin) leaveFeaturedStreams() {
	// They heard of the stream when it connected, which is before it is online.
	if !a.configRepository.GetFederationSetting() || a.configRepository.GetServerURL() == "" || a.stream.GetBroadcaster() == nil {
		return
	}
	if err := a.activitypub.SendStreamWentPrivate(); err != nil {
		log.Errorln("unable to take the stream off the servers that feature it:", err)
	}
}

// MakeGuestLink makes a link that lets people in without the password.
func (a *Admin) MakeGuestLink(w http.ResponseWriter, r *http.Request) {
	a.answerPrivateStream(w, a.privateStream.MakeGuestLink())
}

// RemoveGuestLink voids that link.
func (a *Admin) RemoveGuestLink(w http.ResponseWriter, r *http.Request) {
	a.answerPrivateStream(w, a.privateStream.RemoveGuestLink())
}

// answerPrivateStream sends the settings as they are now. The admin needs them
// because some changes void the guest link.
func (a *Admin) answerPrivateStream(w http.ResponseWriter, err error) {
	for _, reason := range []error{privatestream.ErrPasswordNeeded, privatestream.ErrPasswordLength, privatestream.ErrNotPrivate} {
		if errors.Is(err, reason) {
			webutils.WriteSimpleResponse(w, false, err.Error())
			return
		}
	}
	if err != nil {
		log.Errorln("unable to save who may watch:", err)
		webutils.WriteSimpleResponse(w, false, "unable to save who may watch")
		return
	}

	middleware.DisableCache(w)
	webutils.WriteResponse(w, struct {
		Message       string                 `json:"message"`
		PrivateStream privatestream.Settings `json:"privateStream"`
		Success       bool                   `json:"success"`
	}{Message: "saved", PrivateStream: a.privateStream.Settings(), Success: true})
}
