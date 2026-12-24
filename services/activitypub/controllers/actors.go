package controllers

import (
	"net/http"
	"strings"

	"code.superseriousbusiness.org/activity/streams/vocab"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/activitypub/requests"
)

// ActorHandler handles requests for a single actor.
func (c *Controllers) ActorHandler(w http.ResponseWriter, r *http.Request) {
	isPaused := c.isPaused()
	if !c.configRepository.GetFederationEnabled() && !isPaused {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	pathComponents := strings.Split(r.URL.Path, "/")
	accountName := pathComponents[3]

	if _, valid := c.configRepository.GetFederatedInboxMap()[accountName]; !valid {
		// User is not valid
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if isPaused {
		// The rest of the actor's addresses are closed.
		if len(pathComponents) != 4 {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		c.writeActor(w, accountName, c.builder.MakePausedServiceForAccount(accountName))
		return
	}

	// If this request is for an actor's inbox then pass
	// the request to the inbox controller.
	if len(pathComponents) == 5 && pathComponents[4] == "inbox" {
		c.InboxHandler(w, r)
		return
	} else if len(pathComponents) == 5 && pathComponents[4] == "outbox" {
		c.OutboxHandler(w, r)
		return
	} else if len(pathComponents) == 5 && pathComponents[4] == "followers" {
		// followers list
		c.FollowersHandler(w, r)
		return
	} else if len(pathComponents) == 5 && pathComponents[4] == "following" {
		// following list (none)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	c.writeActor(w, accountName, c.builder.MakeServiceForAccount(accountName))
}

// isPaused reports whether this server only takes no part in the fediverse for as
// long as its stream is private.
func (c *Controllers) isPaused() bool {
	return c.configRepository.GetFederationSetting() && c.configRepository.GetServerURL() != "" && c.configRepository.IsStreamPrivate()
}

func (c *Controllers) writeActor(w http.ResponseWriter, accountName string, person vocab.ActivityStreamsService) {
	publicKey := c.signer.GetPublicKey(c.builder.MakeLocalIRIForAccount(accountName))
	if err := requests.WriteStreamResponse(person, w, publicKey, c.signer); err != nil {
		log.Errorln("unable to write stream response for actor handler", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
