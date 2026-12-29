// Package cleanup deletes once a day what nobody uses anymore: guests of the
// server's own chat who don't come back, accounts whose email address was never
// confirmed, what is left of deleted accounts, and deliveries to the Fediverse that
// were given up.
//
// The conditions are in db/cleanup.sql. In doubt something stays, as a full table
// is better than a deletion that nobody can take back.
package cleanup

import (
	"context"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

const (
	interval = 24 * time.Hour

	// atOnce is how many rows one transaction deletes. The database has a single
	// connection, so everything else waits for it.
	atOnce = 200
	// usualPause is between two transactions, for whoever was waiting.
	usualPause = 20 * time.Millisecond

	// retiredKept is how long the user of a deleted account stays at least. The
	// messages it signed are gone after some hours.
	retiredKept = 24 * time.Hour
	// failedKept is how long a delivery that was given up can be looked into.
	failedKept = 30 * 24 * time.Hour
)

// Accounts are the people who signed up.
type Accounts interface {
	Unconfirmed(now time.Time, limit int) ([]string, error)
	RemoveUnconfirmed(id string, now time.Time) (*models.Account, error)
	KeepWithoutEmail(limit int) (int, error)
	RemoveRetired(before time.Time, limit int) (int, error)
}

// Guests are the people in the server's own chat who have no account.
type Guests interface {
	UseGuests(userIDs []string, now time.Time) error
	DeleteUnusedGuests(now time.Time, limit int) (int, error)
}

// Chat knows who is there now.
type Chat interface {
	ConnectedUsers() []string
	DisconnectUser(userID string)
}

// Deliveries are what is sent to the Fediverse.
type Deliveries interface {
	DeleteFailed(before time.Time, limit int) (int, error)
}

// Deps are what the service needs.
type Deps struct {
	Accounts   Accounts
	Guests     Guests
	Chat       Chat
	Deliveries Deliveries
}

// Service deletes what nobody uses.
type Service struct {
	Deps
	now func() time.Time
	// pause is shorter in tests.
	pause   time.Duration
	running sync.WaitGroup
	cancel  context.CancelFunc
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{Deps: deps, now: time.Now, pause: usualPause, cancel: func() {}}
}

// Start cleans up in the background, now and every day until ctx ends.
func (s *Service) Start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)
	s.running.Go(func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			s.clean(ctx)
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
		}
	})
}

// Stop waits until the transaction that is running has ended, or ctx ends.
func (s *Service) Stop(ctx context.Context) {
	s.cancel()
	stopped := make(chan struct{})
	go func() {
		s.running.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-ctx.Done():
	}
}

// clean deletes what is due. A part that fails is tried again the next day, and does
// not keep the others from being done.
func (s *Service) clean(ctx context.Context) {
	now := s.now()

	guests := 0
	// Whoever is there now has been using it, however long ago they came.
	if err := s.useConnected(ctx, now); err != nil {
		log.Errorln("unable to remember which guests are there, so none are deleted today:", err)
	} else {
		guests = s.inParts(ctx, "guests of the chat", func() (int, error) { return s.Guests.DeleteUnusedGuests(now, atOnce) })
	}
	s.inParts(ctx, "the time to confirm an email address", func() (int, error) { return s.Accounts.KeepWithoutEmail(atOnce) })
	accounts := s.cleanAccounts(ctx, now)
	retired := s.inParts(ctx, "what is left of deleted accounts", func() (int, error) {
		return s.Accounts.RemoveRetired(now.Add(-retiredKept), atOnce)
	})
	deliveries := s.inParts(ctx, "failed deliveries to the Fediverse", func() (int, error) {
		return s.Deliveries.DeleteFailed(now.Add(-failedKept), atOnce)
	})

	if guests+accounts+retired+deliveries > 0 {
		log.Infof("Cleaned up what nobody uses: %d guests of the chat, %d accounts that were never confirmed, %d entries of deleted accounts and %d failed deliveries to the Fediverse.",
			guests, accounts, retired, deliveries)
	}
}

func (s *Service) useConnected(ctx context.Context, now time.Time) error {
	connected := s.Chat.ConnectedUsers()
	for len(connected) > 0 && ctx.Err() == nil {
		part := connected[:min(len(connected), atOnce)]
		if err := s.Guests.UseGuests(part, now); err != nil {
			return err
		}
		connected = connected[len(part):]
		s.wait(ctx)
	}
	return nil
}

// cleanAccounts deletes the accounts whose address was not confirmed in time, each
// in a transaction of its own because much belongs to them.
func (s *Service) cleanAccounts(ctx context.Context, now time.Time) (deleted int) {
	s.inParts(ctx, "accounts that were never confirmed", func() (int, error) {
		ids, err := s.Accounts.Unconfirmed(now, atOnce)
		removed := 0
		for _, id := range ids {
			if ctx.Err() != nil {
				break
			}
			account, err := s.Accounts.RemoveUnconfirmed(id, now)
			if err != nil {
				return removed, err
			}
			if account != nil {
				s.Chat.DisconnectUser(account.UserID)
				removed++
				deleted++
			}
			s.wait(ctx)
		}
		return removed, err
	})
	return deleted
}

// inParts calls deletePart until there is nothing left, with a pause after each, and
// returns how many there were.
func (s *Service) inParts(ctx context.Context, what string, deletePart func() (int, error)) (total int) {
	for ctx.Err() == nil {
		count, err := deletePart()
		total += count
		if err != nil {
			log.Errorf("unable to clean up %s: %v", what, err)
			return total
		}
		if count == 0 {
			return total
		}
		s.wait(ctx)
	}
	return total
}

func (s *Service) wait(ctx context.Context) {
	select {
	case <-time.After(s.pause):
	case <-ctx.Done():
	}
}
