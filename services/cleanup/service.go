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
	// usualLook is how often to look at the clock, and how long after the start the
	// first cleaning waits. Until then guests who were there are connected again.
	usualLook = 10 * time.Minute
	// looksPerDay is after how many of them it cleans again.
	looksPerDay = int(24 * time.Hour / usualLook)

	// longestGap is how long the server can be off without people getting the time
	// back.
	longestGap = 48 * time.Hour
	// clockSlack is how far the clock can be set back without a reason for doubt.
	clockSlack = time.Hour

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
	MoveTimeToConfirmOn(by time.Duration, now time.Time, after string, limit int) (string, error)
}

// Guests are the people in the server's own chat who have no account.
type Guests interface {
	UseGuests(userIDs []string, now time.Time) error
	DeleteUnusedGuests(now time.Time, limit int) (int, error)
	MoveGuestsOn(by time.Duration, now time.Time, after string, limit int) (string, error)
}

// Memory keeps the latest time that was seen on the clock, which is zero at first.
type Memory interface {
	GetCleanupSeen() (time.Time, error)
	SetCleanupSeen(at time.Time) error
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
	Memory     Memory
}

// Service deletes what nobody uses.
type Service struct {
	Deps
	now func() time.Time
	// pause and look are shorter in tests.
	pause   time.Duration
	look    time.Duration
	looks   int
	isSure  bool
	running sync.WaitGroup
	cancel  context.CancelFunc
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{Deps: deps, now: time.Now, pause: usualPause, look: usualLook, cancel: func() {}}
}

// Start cleans up in the background, some minutes from now and then every day until
// ctx ends.
func (s *Service) Start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)
	s.running.Go(func() { s.run(ctx) })
}

func (s *Service) run(ctx context.Context) {
	ticker := time.NewTicker(s.look)
	defer ticker.Stop()

	s.begin(ctx)
	for {
		select {
		case <-ticker.C:
			s.tick(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) begin(ctx context.Context) {
	_, s.isSure = s.checkClock(ctx)
}

// tick looks at the clock, and cleans up the first time and then once a day, if the
// clock was right since the time before.
func (s *Service) tick(ctx context.Context) {
	now, isRight := s.checkClock(ctx)
	s.isSure = s.isSure && isRight
	if s.looks%looksPerDay == 0 {
		if s.isSure {
			s.clean(ctx, now)
		}
		s.isSure = true
	}
	s.looks++
}

// checkClock returns the time, and whether something can be deleted by it. That is
// not so when much time went by since the last look: the server was off, an old backup
// was restored, or the clock is wrong. Nobody could confirm an address or come back
// meanwhile, so everybody gets that time back. When the clock was set back, what was
// stored before can be too far ahead, and is brought back.
func (s *Service) checkClock(ctx context.Context) (now time.Time, isRight bool) {
	now = s.now()
	seen, err := s.Memory.GetCleanupSeen()
	if err != nil {
		log.Errorln("unable to read when the server was last on, so nothing is cleaned up:", err)
		return now, false
	}
	gap := now.Sub(seen)
	isRight = seen.IsZero() || gap <= longestGap && gap >= -clockSlack
	if isRight && gap <= 0 {
		return now, true
	}
	if !isRight {
		log.Warnf("The clock says %s, and the server was last on at %s. Nothing is cleaned up for a day, and nobody loses time because of it.",
			now.UTC().Format(time.DateTime), seen.UTC().Format(time.DateTime))
		if err := s.moveOn(ctx, max(gap, 0), now); err != nil {
			log.Errorln("unable to give people their time back, so nothing is cleaned up:", err)
			return now, false
		}
	}
	// Only after that. When it is interrupted, it is done again.
	if err := s.Memory.SetCleanupSeen(now); err != nil {
		log.Errorln("unable to store that the server is on, so nothing is cleaned up:", err)
		return now, false
	}
	return now, isRight
}

func (s *Service) moveOn(ctx context.Context, by time.Duration, now time.Time) error {
	for _, move := range []func(time.Duration, time.Time, string, int) (string, error){s.Guests.MoveGuestsOn, s.Accounts.MoveTimeToConfirmOn} {
		for after := ""; ; {
			last, err := move(by, now, after, atOnce)
			if err != nil {
				return err
			}
			if last == "" {
				break
			}
			after = last
			s.wait(ctx)
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
	}
	return nil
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
func (s *Service) clean(ctx context.Context, now time.Time) {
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
