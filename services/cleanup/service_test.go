package cleanup

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/siteclockrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/activitypub/workerpool"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/media"
)

// site is the service on a database in a file, as on a real server.
type site struct {
	*Service
	t        *testing.T
	ds       *datastore.Datastore
	users    userrepository.UserRepository
	accounts *accountrepository.Repository
	chat     *chat
}

type chat struct{ connected, disconnected []string }

func (c *chat) ConnectedUsers() []string     { return c.connected }
func (c *chat) DisconnectUser(userID string) { c.disconnected = append(c.disconnected, userID) }

// settingUp is held while a database is made. The migrations use variables of their
// package, and tests run at the same time. A real server only has one database.
var settingUp sync.Mutex

func newSite(t *testing.T) *site {
	t.Helper()
	settingUp.Lock()
	defer settingUp.Unlock()
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "djl-stream.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ds.DB.Close() })
	config, users, repository := configrepository.New(ds), userrepository.New(ds), accountrepository.New(ds)
	settings := models.DefaultPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: 25, From: "hello@example.com", Security: models.SMTPSecurityNone}
	if err := config.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	s := &site{t: t, ds: ds, users: users, accounts: repository, chat: &chat{}}
	s.Service = New(Deps{
		Accounts: accounts.New(accounts.Deps{
			Repository:       repository,
			UserRepository:   users,
			ConfigRepository: config,
			Mailer:           mailer.New(mailer.Deps{ConfigRepository: config}),
			Media:            media.New(media.Deps{Directory: t.TempDir()}),
		}),
		Guests:     users,
		Chat:       s.chat,
		Deliveries: workerpool.New(workerpool.Deps{Datastore: ds}),
		Clock:      siteclockrepository.New(ds),
	})
	return s
}

func (s *site) exec(query string, args ...any) {
	s.t.Helper()
	if _, err := s.ds.DB.Exec(query, args...); err != nil {
		s.t.Fatalf("%s: %v", query, err)
	}
}

func (s *site) count(query string) (count int) {
	s.t.Helper()
	if err := s.ds.DB.QueryRow("SELECT count(*) FROM " + query).Scan(&count); err != nil {
		s.t.Fatalf("%s: %v", query, err)
	}
	return count
}

func (s *site) sampleAccount(name string, confirmBy time.Duration) *models.Account {
	s.t.Helper()
	account, err := s.accounts.Create(accountrepository.NewAccount{Username: name, Email: name, EmailKey: name, HasToConfirm: true})
	if err != nil {
		s.t.Fatal(err)
	}
	s.exec("UPDATE accounts SET confirm_since = 0, confirm_by = ? WHERE id = ?", confirmBy.Seconds(), account.ID)
	return account
}

func TestCleaningUp(t *testing.T) {
	s := newSite(t)
	// They are off on a server, and what refers to something has to go first.
	s.exec("PRAGMA foreign_keys = ON")
	logged := logtest.NewLocal(log.StandardLogger())
	defer log.StandardLogger().ReplaceHooks(log.LevelHooks{})
	now := time.Now().UTC()
	longAgo := now.Add(-200 * 24 * time.Hour)

	idle, _, err := s.users.CreateAnonymousUser("idle")
	if err != nil {
		t.Fatal(err)
	}
	gone, _, err := s.users.CreateAnonymousUser("gone")
	if err != nil {
		t.Fatal(err)
	}
	const siteTime = 1000 * day
	s.exec("UPDATE site_clock SET seconds = ?", siteTime.Seconds())
	s.exec("UPDATE users SET used_at = 0")
	s.chat.connected = []string{idle.ID, idle.ID}
	never := s.sampleAccount("never", siteTime-day)
	s.sampleAccount("waiting", siteTime)
	for id, failedAt := range map[int]any{1: longAgo, 2: now, 3: nil} {
		s.exec("INSERT INTO ap_delivery_queue (id, inbox, payload, actor_iri, activity_type, failed_at) VALUES (?, 'i', 'p', 'a', 'Create', ?)", id, failedAt)
	}

	s.clean(t.Context(), siteTime)
	if s.users.GetUserByID(gone.ID) != nil || s.users.GetUserByID(idle.ID) == nil {
		t.Error("the wrong guests are gone")
	}
	if !slices.Equal(s.chat.disconnected, []string{never.UserID}) || s.count("accounts") != 1 {
		t.Errorf("%v were disconnected, and %d accounts are left", s.chat.disconnected, s.count("accounts"))
	}
	if left := s.count("ap_delivery_queue"); left != 2 {
		t.Errorf("%d deliveries are left", left)
	}
	want := "Cleaned up what nobody uses: 1 guests of the chat, 1 accounts that were never confirmed, 0 entries of deleted accounts and 1 failed deliveries to the Fediverse."
	if entries := logged.AllEntries(); len(entries) != 1 || entries[0].Message != want {
		t.Errorf("logged %v", entries)
	}

	// Two days later only the entry of the account is left to delete.
	logged.Reset()
	s.exec("INSERT INTO user_access_tokens (token, user_id) VALUES ('left over', ?)", never.UserID)
	s.now = func() time.Time { return now.Add(26 * time.Hour) }
	s.clean(t.Context(), siteTime)
	if entries := logged.AllEntries(); len(entries) != 1 || !strings.Contains(entries[0].Message, "0 accounts that were never confirmed, 1 entries of deleted accounts") {
		t.Errorf("logged %v", entries)
	}
	if left := s.count("user_access_tokens"); left != 1 {
		t.Errorf("%d tokens are left", left)
	}
	logged.Reset()
	s.clean(t.Context(), siteTime)
	if entries := logged.AllEntries(); len(entries) != 0 {
		t.Errorf("there was nothing to do, and it logged %v", entries)
	}
}

// refusing is a database that fails for guests who are there.
type refusing struct {
	Guests
	t *testing.T
}

func (refusing) UseGuests([]string) error { return errors.New("no") }

func (r refusing) DeleteUnusedGuests(time.Duration, int) (int, error) {
	r.t.Error("deleted guests who may be there")
	return 0, nil
}

func TestGuestsStayWhenNobodyKnowsWhoIsThere(t *testing.T) {
	s := newSite(t)
	s.Guests = refusing{t: t}
	s.chat.connected = []string{"somebody"}
	s.clean(t.Context(), 1000*day)
}

func TestStopEndsTheWork(t *testing.T) {
	s := newSite(t)
	s.look = time.Millisecond
	s.Start(t.Context())
	time.Sleep(20 * time.Millisecond)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	s.Stop(ctx)
	if ctx.Err() != nil {
		t.Error("it did not stop")
	}
}

func TestPartsGetSmallerOnASlowDisk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Service{pause: usualPause}
		var limits []int
		left := 3 * atOnce
		start := time.Now()
		var busy time.Duration
		total := s.inParts(t.Context(), "something", func(limit int) (int, error) {
			limits = append(limits, limit)
			count := min(limit, left)
			left -= count
			// Slow at first, and fast later.
			each := time.Millisecond
			if left < atOnce {
				each = time.Microsecond
			}
			busy += time.Duration(count) * each
			time.Sleep(time.Duration(count) * each)
			return count, nil
		})
		if total != 3*atOnce {
			t.Errorf("%d are gone", total)
		}
		if limits[0] != atOnce || slices.Min(limits) > 100 || limits[len(limits)-1] <= slices.Min(limits) {
			t.Errorf("the parts were %v", limits)
		}
		if took := time.Since(start); busy > took*6/10 {
			t.Errorf("others had to wait for %v of %v", busy, took)
		}
	})
}

// Everything else waits while a transaction runs, because the database has one
// connection. So this looks at the longest time that a request has to wait.
func TestOthersGetTheDatabaseInBetween(t *testing.T) {
	const guests = 100_000
	s := newSite(t)
	s.pause = time.Millisecond
	const siteTime = 1000 * day
	s.exec("UPDATE site_clock SET seconds = ?", siteTime.Seconds())
	s.exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < ?)
		INSERT INTO users (id, display_name, display_color, previous_names, used_at) SELECT 'guest' || i, 'guest' || i, 1, 'guest' || i, 0 FROM n`, guests)
	s.exec("INSERT INTO user_access_tokens (token, user_id) SELECT 'token of ' || id, id FROM users")
	s.exec("UPDATE users SET used_at = CASE WHEN CAST(substr(id, 6) AS INTEGER) % 20 = 0 THEN ? END WHERE CAST(substr(id, 6) AS INTEGER) % 10 = 0", siteTime.Seconds())
	for _, name := range []string{"one", "two", "three"} {
		s.sampleAccount(name, 0)
	}

	// Alone first, as the machine may be busy.
	ask := func() time.Duration {
		start := time.Now()
		if s.users.GetUserByID("guest10") == nil {
			t.Error("guest10 is gone")
		}
		return time.Since(start)
	}
	var alone time.Duration
	for range 1000 {
		alone = max(alone, ask())
	}

	done := make(chan time.Duration)
	go func() {
		start := time.Now()
		s.clean(t.Context(), siteTime)
		done <- time.Since(start)
	}()
	var waits []time.Duration
	for {
		select {
		case took := <-done:
			slices.Sort(waits)
			longest := waits[len(waits)-1]
			t.Logf("deleting took %v. Of %d requests half waited up to %v, 99%% up to %v, and the longest %v. Alone the longest took %v.",
				took, len(waits), waits[len(waits)/2], waits[len(waits)*99/100], longest, alone)
			if left := s.count("users WHERE id LIKE 'guest%'"); left != guests/10 {
				t.Errorf("%d guests are left", left)
			}
			if left := s.count("user_access_tokens"); left != guests/10 {
				t.Errorf("%d tokens are left", left)
			}
			// It is some milliseconds. This is for a machine that does much else.
			if median := waits[len(waits)/2]; median > 100*time.Millisecond {
				t.Errorf("requests waited %v", median)
			}
			// Not the longest: once in a while a disk makes everybody wait.
			if most := waits[len(waits)*99/100]; most > time.Second {
				t.Errorf("one request in a hundred waited %v", most)
			}
			return
		default:
			waits = append(waits, ask())
			time.Sleep(time.Millisecond)
		}
	}
}
