// Package announcementrepository stores the emails that the operator writes to
// everybody with an account, and who has got them.
package announcementrepository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Reasons for not changing an announcement.
var (
	ErrNotFound = errors.New("there is no such announcement")
	// ErrBusy is returned while another one is being sent.
	ErrBusy = errors.New("another announcement is being sent")
)

// State is how far an announcement is.
type State string

// The states of an announcement.
const (
	Sending State = "sending"
	Stopped State = "stopped"
	Done    State = "done"
)

// Outcome is what became of the email to one person.
type Outcome string

// The outcomes of an email. One that is waiting has none yet.
const (
	waiting  Outcome = "waiting"
	onItsWay Outcome = "sending"
	Sent     Outcome = "sent"
	Failed   Outcome = "failed"
	Unsure   Outcome = "unsure"
)

const (
	// listed is how many announcements are listed.
	listed = 20
	// failuresShown is how many people are named who did not get one.
	failuresShown = 50
	// interrupted is why nobody knows whether an email arrived.
	interrupted = "The server was stopped while it sent this."
)

// Draft is an announcement before it is sent.
type Draft struct {
	Subject, Body    string
	IncludeSuspended bool
	PerHour          int
}

// Announcement is an email to everybody, and how far it is.
type Announcement struct {
	Draft
	ID            string
	State         State
	Problem       string
	CreatedAt     time.Time
	LastAttemptAt time.Time
	FinishedAt    *time.Time

	Waiting, Sent, Failed, Unsure int
	Failures                      []Failure
}

// Failure is somebody who did not get the email, as far as is known.
type Failure struct {
	Username, Reason string
	Unsure           bool
}

// Audience is how many people there are to write to.
type Audience struct {
	Active, Suspended, Unconfirmed int
}

// Recipient is who gets the next email.
type Recipient struct {
	AccountID, Email string
}

// Repository stores announcements.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// Audience counts the accounts.
func (r *Repository) Audience() (Audience, error) {
	row, err := r.datastore.GetQueries().CountAnnouncementAudience(context.Background())
	return Audience{Active: int(row.Active), Suspended: int(row.Suspended), Unconfirmed: int(row.Unconfirmed)}, err
}

// Add stores an announcement together with everybody who is to get it, and
// returns ErrBusy while another one is being sent.
func (r *Repository) Add(draft Draft) (*Announcement, error) {
	id := rand.Text()
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		if err := notBusy(ctx, q); err != nil {
			return err
		}
		if err := q.AddAnnouncement(ctx, db.AddAnnouncementParams{
			ID:               id,
			Subject:          draft.Subject,
			Body:             draft.Body,
			IncludeSuspended: draft.IncludeSuspended,
			PerHour:          int64(draft.PerHour),
			CreatedAt:        time.Now().UTC(),
		}); err != nil {
			return err
		}
		return q.AddAnnouncementRecipients(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	return r.ByID(id)
}

func notBusy(ctx context.Context, q *db.Queries) error {
	_, err := q.GetSendingAnnouncement(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrBusy
}

// ByID returns ErrNotFound when there is none.
func (r *Repository) ByID(id string) (*Announcement, error) {
	row, err := r.datastore.GetQueries().GetAnnouncement(context.Background(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	announcement := toAnnouncement(row)
	return announcement, r.count(announcement)
}

// Latest returns the latest announcements, the newest first.
func (r *Repository) Latest() ([]Announcement, error) {
	rows, err := r.datastore.GetQueries().GetAnnouncements(context.Background(), listed)
	if err != nil {
		return nil, err
	}
	announcements := make([]Announcement, 0, len(rows))
	for _, row := range rows {
		announcement := toAnnouncement(row)
		if err := r.count(announcement); err != nil {
			return nil, err
		}
		announcements = append(announcements, *announcement)
	}
	return announcements, nil
}

// Current returns the announcement that is being sent without its numbers, or nil.
func (r *Repository) Current() (*Announcement, error) {
	row, err := r.datastore.GetQueries().GetSendingAnnouncement(context.Background())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toAnnouncement(row), nil
}

// Next takes the next person off the list, or returns nil when nobody is left. It
// is written down before the email is sent, so that whatever happens then, nobody
// gets it twice.
func (r *Repository) Next(id string) (*Recipient, error) {
	var recipient *Recipient
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		row, err := q.GetNextAnnouncementRecipient(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		recipient = &Recipient{AccountID: row.ID, Email: row.Email}
		if err := setOutcome(ctx, q, id, row.ID, onItsWay, ""); err != nil {
			return err
		}
		return q.TouchAnnouncement(ctx, db.TouchAnnouncementParams{LastAttemptAt: now(), ID: id})
	})
	if err != nil {
		return nil, err
	}
	return recipient, nil
}

// SetOutcome stores what became of the email to somebody.
func (r *Repository) SetOutcome(id, accountID string, outcome Outcome, problem string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return setOutcome(ctx, q, id, accountID, outcome, problem)
	})
}

func setOutcome(ctx context.Context, q *db.Queries, id, accountID string, outcome Outcome, problem string) error {
	return q.SetAnnouncementRecipient(ctx, db.SetAnnouncementRecipientParams{
		State: string(outcome), Problem: problem, ChangedAt: time.Now().UTC(), AnnouncementID: id, AccountID: accountID,
	})
}

// Finish marks an announcement as done. Whoever is left can't get it anymore.
func (r *Repository) Finish(id string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		if _, err := q.SetAnnouncementState(ctx, db.SetAnnouncementStateParams{State: string(Done), FinishedAt: now(), ID: id}); err != nil {
			return err
		}
		return q.DropWaitingRecipients(ctx, id)
	})
}

// Stop ends the sending for now. problem is why, unless the operator wanted it.
func (r *Repository) Stop(id, problem string) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		_, err := q.SetAnnouncementState(ctx, db.SetAnnouncementStateParams{State: string(Stopped), Problem: problem, ID: id})
		return err
	})
}

// Resume goes on with an announcement, and tries again where it surely failed.
func (r *Repository) Resume(id string, perHour int) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		if _, err := q.GetAnnouncement(ctx, id); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if err := notBusy(ctx, q); err != nil {
			return err
		}
		if err := q.RetryAnnouncementFailures(ctx, id); err != nil {
			return err
		}
		return q.ResumeAnnouncement(ctx, db.ResumeAnnouncementParams{PerHour: int64(perHour), ID: id})
	})
}

// GiveUpInterrupted is for the start of the server. Nobody knows whether an email
// that was on its way when it ended has arrived.
func (r *Repository) GiveUpInterrupted() error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.GiveUpInterruptedRecipients(ctx, interrupted)
	})
}

func (r *Repository) count(announcement *Announcement) error {
	ctx, q := context.Background(), r.datastore.GetQueries()
	counts, err := q.CountAnnouncementRecipients(ctx, announcement.ID)
	if err != nil {
		return err
	}
	for _, row := range counts {
		people := int(row.People)
		switch Outcome(row.State) {
		case waiting, onItsWay:
			announcement.Waiting += people
		case Sent:
			announcement.Sent = people
		case Failed:
			announcement.Failed = people
		case Unsure:
			announcement.Unsure = people
		}
	}
	if announcement.Failed+announcement.Unsure == 0 {
		return nil
	}
	failures, err := q.GetAnnouncementFailures(ctx, db.GetAnnouncementFailuresParams{AnnouncementID: announcement.ID, Limit: failuresShown})
	if err != nil {
		return err
	}
	for _, row := range failures {
		announcement.Failures = append(announcement.Failures, Failure{Username: row.Username, Reason: row.Problem, Unsure: Outcome(row.State) == Unsure})
	}
	return nil
}

// change runs f in a transaction. f must only use the queries it is given, as
// the database has a single connection.
func (r *Repository) change(f func(context.Context, *db.Queries) error) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	ctx := context.Background()
	tx, err := r.datastore.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if err := f(ctx, r.datastore.GetQueries().WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func now() sql.NullTime {
	return sql.NullTime{Time: time.Now().UTC(), Valid: true}
}

func toAnnouncement(row db.Announcement) *Announcement {
	announcement := &Announcement{
		Draft: Draft{
			Subject:          row.Subject,
			Body:             row.Body,
			IncludeSuspended: row.IncludeSuspended,
			PerHour:          int(row.PerHour),
		},
		ID:            row.ID,
		State:         State(row.State),
		Problem:       row.Problem,
		CreatedAt:     row.CreatedAt,
		LastAttemptAt: row.LastAttemptAt.Time,
	}
	if row.FinishedAt.Valid {
		announcement.FinishedAt = &row.FinishedAt.Time
	}
	return announcement
}
