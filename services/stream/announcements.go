package stream

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/activitypub"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/notifications"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
	"github.com/Anthonysu798/djl-stream/yp"
)

// Announcements are told how a stream goes, and tell everybody who wants to
// know. A lost connection that the stream rides out is not announced. The calls
// for one stream come in this order, but Playable can come late, after the end.
type Announcements interface {
	// Started is called when a stream has gone live. Its video follows.
	Started()
	// Playable is called once, when there is video to watch.
	Playable()
	// Ending is called right before the stream counts as offline.
	Ending()
	// Offline is called right after that. Nobody may be told anymore that the
	// stream is live.
	Offline()
	// Ended is called once what is known about the stream was saved. It is left
	// out for one that failed before it had any settings.
	Ended()
}

// serverAnnouncements are those of the server's own stream: to the chat, the
// directory, the webhooks, the fediverse and everybody who asked for
// notifications.
type serverAnnouncements struct {
	chat             *chat.Service
	webhooks         *webhooks.Service
	yp               *yp.YP
	activitypub      *activitypub.Service
	datastore        *datastore.Datastore
	configRepository configrepository.ConfigRepository

	// cancelNotifications cancels the delayed live-notification
	// dispatcher when a stream ends before the notification fires.
	cancelNotifications context.CancelFunc

	// lastNotified is the last time we sent the live-going-online
	// notification; used to debounce re-notifications when a stream
	// flaps.
	lastNotified *time.Time
}

func (a *serverAnnouncements) Started() {
	if a.yp != nil {
		a.yp.Start()
	}

	a.webhooks.SendStreamStatusEvent(models.StreamStarted)

	_ = a.chat.SendSystemAction("Stay tuned, the stream is **starting**!", true)
	a.chat.SendAllWelcomeMessage()

	// Send delayed notification messages.
	a.cancelNotifications = a.startLiveStreamNotificationsTimer()

	// Let peer DJL Stream servers refresh their featured-streams listing.
	// Send one Offer immediately so a go-live propagates to followers
	// without waiting for the first periodic tick, then start the ticker
	// to keep the listing fresh for the duration of the stream.
	if a.configRepository.GetFederationEnabled() {
		if err := a.activitypub.SendStreamPing(); err != nil {
			log.Errorf("unable to send immediate go-live stream ping: %v", err)
		}
		a.activitypub.StartStreamPingTicker()
	}
}

func (a *serverAnnouncements) Playable() {}

func (a *serverAnnouncements) Ending() {
	_ = a.chat.SendSystemAction("The stream is ending.", true)
}

func (a *serverAnnouncements) Offline() {
	// Stop the federated stream-ping ticker so we don't keep advertising
	// that we are live after the stream has ended, then tell followers we've
	// gone offline so they drop us from the live section of their
	// featured-streams directory immediately instead of waiting for the
	// staleness sweep.
	a.activitypub.StopStreamPingTicker()
	if a.configRepository.GetFederationEnabled() {
		if err := a.activitypub.SendStreamGoingOffline(); err != nil {
			log.Errorf("unable to send stream-offline Leave activity: %v", err)
		}
	}

	if a.cancelNotifications != nil {
		a.cancelNotifications()
	}
	if a.yp != nil {
		a.yp.Stop()
	}
}

func (a *serverAnnouncements) Ended() {
	a.webhooks.SendStreamStatusEvent(models.StreamStopped)
}

func (a *serverAnnouncements) startLiveStreamNotificationsTimer() context.CancelFunc {
	// Send delayed notification messages.
	c, cancelFunc := context.WithCancel(context.Background())
	go func(c context.Context) {
		select {
		case <-time.After(time.Minute * 2.0):
			if a.lastNotified != nil && time.Since(*a.lastNotified) < 10*time.Minute {
				return
			}

			// Send Fediverse message.
			if a.configRepository.GetFederationEnabled() {
				log.Traceln("Sending Federated Go Live message.")
				if err := a.activitypub.SendLive(); err != nil {
					log.Errorln(err)
				}
			}

			// Send notification to those who have registered for them.
			if notificationService, err := notifications.New(a.datastore, a.configRepository); err != nil {
				log.Errorln(err)
			} else {
				notificationService.Notify()
			}

			now := time.Now()
			a.lastNotified = &now
		case <-c.Done():
		}
	}(c)

	return cancelFunc
}
