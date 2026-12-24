package notificationsrepository

import (
	"context"
	"database/sql"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/notifications/browser"
)

type NotificationsRepository interface {
	// session is how a visitor to a private stream had signed in.
	AddNotification(channel, destination, session string) error
	RemoveNotificationForChannel(channel, destination string) error
	GetNotificationDestinationsForChannel(channel string) ([]string, error)
	Setup()
}

// SqlNotificationsRepository handles database operations for notifications.
type SqlNotificationsRepository struct {
	datastore        *datastore.Datastore
	configRepository configrepository.ConfigRepository
}

// Setup will perform any pre-use setup for the notifier.
// The notifications table itself is created by the goose migrations package.
func (n *SqlNotificationsRepository) Setup() {
	n.initializeBrowserPushIfNeeded()
}

func (n *SqlNotificationsRepository) initializeBrowserPushIfNeeded() {
	pubKey, _ := n.configRepository.GetBrowserPushPublicKey()
	privKey, _ := n.configRepository.GetBrowserPushPrivateKey()

	// We need browser push keys so people can register for pushes.
	if pubKey == "" || privKey == "" {
		browserPrivateKey, browserPublicKey, err := browser.GenerateBrowserPushKeys()
		if err != nil {
			log.Errorln("unable to initialize browser push notification keys", err)
		}

		if err := n.configRepository.SetBrowserPushPrivateKey(browserPrivateKey); err != nil {
			log.Errorln("unable to set browser push private key", err)
		}

		if err := n.configRepository.SetBrowserPushPublicKey(browserPublicKey); err != nil {
			log.Errorln("unable to set browser push public key", err)
		}
	}

	// Enable browser push notifications by default.
	if !n.configRepository.GetHasPerformedInitialNotificationsConfig() {
		_ = n.configRepository.SetBrowserPushConfig(models.BrowserNotificationConfiguration{Enabled: true, GoLiveMessage: config.GetDefaults().FederationGoLiveMessage})
		_ = n.configRepository.SetHasPerformedInitialNotificationsConfig(true)
	}
}

// New creates a new instance of the NotificationsRepository.
func New(datastore *datastore.Datastore, configRepository configrepository.ConfigRepository) NotificationsRepository {
	return &SqlNotificationsRepository{
		datastore:        datastore,
		configRepository: configRepository,
	}
}

// AddNotification saves a new user notification destination.
func (n *SqlNotificationsRepository) AddNotification(channel, destination, session string) error {
	return n.datastore.GetQueries().AddNotification(context.Background(), db.AddNotificationParams{
		Channel:     channel,
		Destination: destination,
		Session:     session,
	})
}

// RemoveNotificationForChannel removes a notification destination.
func (n *SqlNotificationsRepository) RemoveNotificationForChannel(channel, destination string) error {
	log.Debugln("Removing notification for channel", channel)

	return n.datastore.GetQueries().RemoveNotificationDestinationForChannel(context.Background(), db.RemoveNotificationDestinationForChannelParams{
		Channel:     channel,
		Destination: destination,
	})
}

// GetNotificationDestinationsForChannel will return a collection of
// destinations to notify for a given channel. On a private stream these are only
// the ones added since everybody last had to enter the password: the others may
// belong to people who don't have it. Guests whose link was replaced or removed
// are dropped for good.
func (n *SqlNotificationsRepository) GetNotificationDestinationsForChannel(channel string) ([]string, error) {
	private, err := n.configRepository.GetPrivateStream()
	if err != nil {
		return nil, errors.Wrap(err, "unable to tell who may be notified")
	}
	// Here, and not when the link is replaced, so that nobody slips through who
	// subscribes at that moment.
	if err := n.datastore.GetQueries().RemoveNotificationsOfFormerGuests(context.Background(), db.RemoveNotificationsOfFormerGuestsParams{
		Guests:        models.GuestSessionPrefix + "%",
		CurrentGuests: private.GuestSession(),
	}); err != nil {
		return nil, errors.Wrap(err, "unable to remove the notifications of former guests")
	}

	var result []string
	if private.Enabled {
		result, err = n.datastore.GetQueries().GetRecentNotificationDestinationsForChannel(context.Background(), db.GetRecentNotificationDestinationsForChannelParams{
			Channel:   channel,
			CreatedAt: sql.NullTime{Time: private.SessionsSince.UTC(), Valid: true},
		})
	} else {
		result, err = n.datastore.GetQueries().GetNotificationDestinationsForChannel(context.Background(), channel)
	}
	if err != nil {
		return nil, errors.Wrap(err, "unable to query notification destinations for channel "+channel)
	}

	return result, nil
}
