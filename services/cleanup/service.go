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
	// lookInterval is how often it is stored that the server is on.
	lookInterval = time.Minute
	// firstWait is how long the server has to be on before it cleans up. Until then
	// guests who were there are connected again.
	firstWait = 10 * time.Minute
	// longestInBetween is how much of the time since the last cleaning is believed. It
	// is a day when all is well. A clock that is far ahead would delete everybody.
	longestInBetween = 2 * interval
	// longWithout is after how long without cleaning up the log says so.
	longWithout = 7 * 24 * time.Hour

	// atOnce is how many rows one transaction deletes. The database has a single
	// connection, so everything else waits for it.
	atOnce = 200
	// usualPause is between two transactions, for whoever was waiting.
	usualPause = 20 * time.Millisecond
	// longPart is how long others may have to wait for one of them.
	longPart = 100 * time.Millisecond

	// retiredKept is how long the user of a deleted account stays at least. The
	// messages it signed are gone after some hours.
	retiredKept = 24 * time.Hour
	// failedKept is how long a delivery that was given up can be looked into.
	failedKept = 30 * 24 * time.Hour
)

// Accounts are the people who signed up.
type Accounts interface {
	Unconfirmed(siteTime time.Duration, limit int) ([]string, error)
	RemoveUnconfirmed(id string, siteTime time.Duration) (*models.Account, error)
	KeepWithoutEmail(limit int) (int, error)
	RemoveRetired(before time.Time, limit int) (int, error)
}

// Guests are the people in the server's own chat who have no account.
type Guests interface {
	UseGuests(userIDs []string) error
	CountGuestsFromNow(limit int) (int, error)
	DeleteUnusedGuests(siteTime time.Duration, limit int) (int, error)
}

// Clock counts how long the site has been on, all runs of the server together. The
// time of people is measured with it and not with the time of day: that goes on while
// the server is off, and somebody can set it.
type Clock interface {
	// Advance returns a negative cleanedAt when it was never cleaned up.
	Advance(by time.Duration, timeOfDay time.Time) (now, cleanedAt time.Duration, err error)
	SetBack(to time.Duration) error
	SetCleaned() error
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
	Clock      Clock
}

// Service deletes what nobody uses.
type Service struct {
	Deps
	// now is the time of day. It is for what is not about people, and can keep the
	// clock from going too fast.
	now func() time.Time
	// uptime is how long this process has been running. Nobody can set it.
	uptime func() time.Duration
	// counted is how much of it was added to the clock or left out.
	counted time.Duration
	// failing is set while the clock can't be stored, for one line in the log.
	failing bool
	// warned is set once the log says that it was not cleaned up for long.
	warned bool
	// pause and look are shorter in tests.
	pause   time.Duration
	look    time.Duration
	running sync.WaitGroup
	cancel  context.CancelFunc
}

// New returns a Service.
func New(deps Deps) *Service {
	started := time.Now()
	return &Service{
		Deps:   deps,
		now:    time.Now,
		uptime: func() time.Duration { return time.Since(started) },
		pause:  usualPause,
		look:   lookInterval,
		cancel: func() {},
	}
}

// Start cleans up in the background, some minutes from now and then every day until
// ctx ends.
func (s *Service) Start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)
	s.running.Go(func() {
		ticker := time.NewTicker(s.look)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.tick(ctx)
			case <-ctx.Done():
				s.end()
				return
			}
		}
	})
}

// tick counts the time since the last look, and cleans up when it is time for that.
func (s *Service) tick(ctx context.Context) {
	siteTime, cleanedAt, err := s.count()
	if err != nil {
		if !s.failing {
			log.Errorln("unable to store that the server is on, so nothing is cleaned up:", err)
		}
		s.failing = true
		return
	}
	s.failing = false
	without := siteTime - max(cleanedAt, 0)
	if without >= longWithout && !s.warned {
		log.Warnf("What nobody uses was not cleaned up for %d days. The server has to be on for %d minutes at a time for that.",
			int(without/(24*time.Hour)), int(firstWait/time.Minute))
		s.warned = true
	}
	if s.uptime() < firstWait || (cleanedAt >= 0 && without < interval) {
		return
	}
	if latest := max(cleanedAt, 0) + longestInBetween; siteTime > latest {
		log.Warnf("The server was on for %d hours since the last time it cleaned up. That may be wrong, so only %d of them count.",
			int(without/time.Hour), int(longestInBetween/time.Hour))
		if err := s.Clock.SetBack(latest); err != nil {
			log.Errorln("unable to set back the clock of the site, so nothing is cleaned up:", err)
			return
		}
		siteTime = latest
	}
	s.clean(ctx, siteTime)
	if ctx.Err() != nil {
		return
	}
	if err := s.Clock.SetCleaned(); err != nil {
		log.Errorln("unable to store that it was cleaned up:", err)
	}
	s.warned = false
}

// count adds the time since the last look to the clock. In doubt it is less than
// there was, so that nobody loses time.
func (s *Service) count() (siteTime, cleanedAt time.Duration, err error) {
	since := (s.uptime() - s.counted).Truncate(time.Second)
	// When there is much more in between, the server was not there, for example because
	// its container was paused.
	siteTime, cleanedAt, err = s.Clock.Advance(min(since, 2*s.look), s.now())
	if err == nil {
		s.counted += since
	}
	return siteTime, cleanedAt, err
}

// end counts the last seconds. Servers that are often started again would have less
// time than there was.
func (s *Service) end() {
	if _, _, err := s.count(); err != nil {
		log.Errorln("unable to store that the server was on:", err)
	}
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

// clean deletes what is due after the site has been on for siteTime. A part that
// fails is tried again the next day, and does not keep the others from being done.
func (s *Service) clean(ctx context.Context, siteTime time.Duration) {
	now, guests := s.now(), 0
	// Whoever is there now has been using it, however long ago they came.
	if err := s.useConnected(ctx); err != nil {
		log.Errorln("unable to remember which guests are there, so none are deleted today:", err)
	} else {
		s.inParts(ctx, "the time of new guests", s.Guests.CountGuestsFromNow)
		guests = s.inParts(ctx, "guests of the chat", func(limit int) (int, error) { return s.Guests.DeleteUnusedGuests(siteTime, limit) })
	}
	s.inParts(ctx, "the time to confirm an email address", s.Accounts.KeepWithoutEmail)
	accounts := s.cleanAccounts(ctx, siteTime)
	retired := s.inParts(ctx, "what is left of deleted accounts", func(limit int) (int, error) {
		return s.Accounts.RemoveRetired(now.Add(-retiredKept), limit)
	})
	deliveries := s.inParts(ctx, "failed deliveries to the Fediverse", func(limit int) (int, error) {
		return s.Deliveries.DeleteFailed(now.Add(-failedKept), limit)
	})

	if guests+accounts+retired+deliveries > 0 {
		log.Infof("Cleaned up what nobody uses: %d guests of the chat, %d accounts that were never confirmed, %d entries of deleted accounts and %d failed deliveries to the Fediverse.",
			guests, accounts, retired, deliveries)
	}
}

func (s *Service) useConnected(ctx context.Context) error {
	connected := s.Chat.ConnectedUsers()
	for len(connected) > 0 && ctx.Err() == nil {
		part := connected[:min(len(connected), atOnce)]
		if err := s.Guests.UseGuests(part); err != nil {
			return err
		}
		connected = connected[len(part):]
		s.wait(ctx)
	}
	return nil
}

// cleanAccounts deletes the accounts whose address was not confirmed in time, each
// in a transaction of its own because much belongs to them.
func (s *Service) cleanAccounts(ctx context.Context, siteTime time.Duration) (deleted int) {
	for ctx.Err() == nil {
		ids, err := s.Accounts.Unconfirmed(siteTime, atOnce)
		before := deleted
		for _, id := range ids {
			if ctx.Err() != nil {
				return deleted
			}
			start := time.Now()
			var account *models.Account
			if account, err = s.Accounts.RemoveUnconfirmed(id, siteTime); err != nil {
				break
			}
			took := time.Since(start)
			if account != nil {
				s.Chat.DisconnectUser(account.UserID)
				deleted++
			}
			s.waitFor(ctx, max(s.pause, took))
		}
		if err != nil {
			log.Errorln("unable to clean up accounts that were never confirmed:", err)
			return deleted
		}
		if deleted == before {
			return deleted
		}
	}
	return deleted
}

// inParts calls deletePart until there is nothing left, and returns how many there
// were. Everybody else waits during a part, so on a slow disk the parts get smaller,
// and the pause after each is as long as the part was.
func (s *Service) inParts(ctx context.Context, what string, deletePart func(limit int) (int, error)) (total int) {
	limit := atOnce
	for ctx.Err() == nil {
		start := time.Now()
		count, err := deletePart(limit)
		took := time.Since(start)
		total += count
		if err != nil {
			log.Errorf("unable to clean up %s: %v", what, err)
			return total
		}
		if count == 0 {
			return total
		}
		if took > longPart {
			limit = max(1, limit/2)
		} else if took < longPart/4 {
			limit = min(atOnce, limit*2)
		}
		s.waitFor(ctx, max(s.pause, took))
	}
	return total
}

func (s *Service) wait(ctx context.Context) { s.waitFor(ctx, s.pause) }

func (s *Service) waitFor(ctx context.Context, pause time.Duration) {
	select {
	case <-time.After(pause):
	case <-ctx.Done():
	}
}
