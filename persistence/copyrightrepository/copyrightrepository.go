// Package copyrightrepository stores notices about copyright.
package copyrightrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/teris-io/shortid"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// ErrHandled is returned for a notice that is not new anymore.
var ErrHandled = errors.New("this notice was handled already")

// Repository stores the notices.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// Add stores a new notice, and returns it with its ID. It returns
// models.ErrAccountNotFound when the account that it is about is gone.
func (r *Repository) Add(notice models.CopyrightNotice) (*models.CopyrightNotice, error) {
	id, err := shortid.Generate()
	if err != nil {
		return nil, err
	}
	notice.ID = id
	notice.State = models.CopyrightNoticeNew
	notice.TellClaimant = true

	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	added, err := r.datastore.GetQueries().AddCopyrightNotice(context.Background(), db.AddCopyrightNoticeParams{
		ID:            notice.ID,
		Reference:     notice.Reference,
		Source:        string(notice.Source),
		ReceivedAt:    notice.ReceivedAt.UTC(),
		Claimant:      notice.Claimant,
		ClaimantEmail: notice.ClaimantEmail,
		Channel:       notice.Channel,
		AccountID:     notice.AccountID,
		HappenedAt:    nullTime(notice.HappenedAt),
		Content:       notice.Content,
		KeepUntil:     notice.KeepUntil.UTC(),
	})
	if err != nil {
		return nil, err
	}
	if added == 0 {
		return nil, models.ErrAccountNotFound
	}
	return &notice, nil
}

// Notice returns models.ErrCopyrightNoticeNotFound when there is none.
func (r *Repository) Notice(id string) (*models.CopyrightNotice, error) {
	row, err := r.datastore.GetQueries().GetCopyrightNotice(context.Background(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrCopyrightNoticeNotFound
	}
	if err != nil {
		return nil, err
	}
	notice := fromRow(row)
	return &notice, nil
}

// Notices returns some of the notices without their content, and how many there are.
// Those that the operator has to do something about come first, then the latest.
func (r *Repository) Notices(offset, limit int) ([]models.CopyrightNotice, int, error) {
	ctx, q := context.Background(), r.datastore.GetQueries()
	total, err := q.CountCopyrightNotices(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.GetCopyrightNotices(ctx, db.GetCopyrightNoticesParams{Limit: int64(limit), Offset: int64(offset)})
	notices := make([]models.CopyrightNotice, 0, len(rows))
	for _, row := range rows {
		notices = append(notices, fromRow(db.CopyrightNotice{
			ID:            row.ID,
			Reference:     row.Reference,
			Source:        row.Source,
			ReceivedAt:    row.ReceivedAt,
			Claimant:      row.Claimant,
			ClaimantEmail: row.ClaimantEmail,
			Channel:       row.Channel,
			AccountID:     row.AccountID,
			HappenedAt:    row.HappenedAt,
			State:         row.State,
			HandledAt:     row.HandledAt,
			Reason:        row.Reason,
			TellClaimant:  row.TellClaimant,
			ToldAt:        row.ToldAt,
			CourtAt:       row.CourtAt,
			RecordID:      row.RecordID,
			KeepUntil:     row.KeepUntil,
		}))
	}
	return notices, int(total), err
}

// CountOpen returns how many notices the operator has to do something about.
func (r *Repository) CountOpen() (int, error) {
	count, err := r.datastore.GetQueries().CountOpenCopyrightNotices(context.Background())
	return int(count), err
}

// CountWaiting returns how many notices from the form nobody has handled.
func (r *Repository) CountWaiting() (int, error) {
	count, err := r.datastore.GetQueries().CountWaitingCopyrightNotices(context.Background())
	return int(count), err
}

// SetRecord notes which record says whose channel it was.
func (r *Repository) SetRecord(id, recordID string) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().SetCopyrightNoticeRecord(context.Background(), db.SetCopyrightNoticeRecordParams{RecordID: recordID, ID: id})
}

// Handled is what became of a notice.
type Handled struct {
	State        models.CopyrightNoticeState
	At           time.Time
	Reason       string
	TellClaimant bool
	KeepUntil    time.Time
	// IsSpam empties the notice and ends the record that was made for it.
	IsSpam bool
}

// SetHandled says what became of a new notice. For any other it returns
// ErrHandled.
func (r *Repository) SetHandled(id string, handled Handled) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		changed, err := q.SetCopyrightNoticeHandled(ctx, db.SetCopyrightNoticeHandledParams{
			ID:           id,
			State:        string(handled.State),
			HandledAt:    nullTime(&handled.At),
			Reason:       handled.Reason,
			TellClaimant: handled.TellClaimant,
			KeepUntil:    handled.KeepUntil.UTC(),
		})
		if err != nil {
			return err
		}
		if changed == 0 {
			return ErrHandled
		}
		if !handled.IsSpam {
			return nil
		}
		if err := q.ClearCopyrightNoticeContent(ctx, id); err != nil {
			return err
		}
		return dropRecord(ctx, q, id)
	})
}

// dropRecord takes a notice away from its record. The record then ends with the
// other notices that need it, or at once without any. One that the operator keeps
// for longer than the notices do has another reason, and stays as it is, and so does
// one that a court needs.
func dropRecord(ctx context.Context, q *db.Queries, id string) error {
	notice, err := q.GetCopyrightNotice(ctx, id)
	if err != nil {
		return err
	}
	if notice.CourtAt.Valid {
		return nil
	}
	record, err := q.GetAccountRecord(ctx, notice.RecordID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	notices, err := q.GetCopyrightNoticesOfRecord(ctx, record.ID)
	if err != nil {
		return err
	}
	var withIt, withoutIt time.Time
	for i := range notices {
		until := models.CopyrightRecordUntil(notices[i].ReceivedAt, notices[i].CourtAt.Valid)
		if until.After(withIt) {
			withIt = until
		}
		if notices[i].ID != id && until.After(withoutIt) {
			withoutIt = until
		}
	}
	if record.KeepUntil.After(withIt) {
		return nil
	}
	if err := q.SetCopyrightNoticeRecord(ctx, db.SetCopyrightNoticeRecordParams{ID: id}); err != nil {
		return err
	}
	if withoutIt.IsZero() {
		return q.DeleteAccountRecord(ctx, record.ID)
	}
	return q.SetAccountRecordKeepUntil(ctx, db.SetAccountRecordKeepUntilParams{KeepUntil: withoutIt, ID: record.ID})
}

// change runs f in a transaction. f must only use the queries it is given, as the
// database has a single connection.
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

// SetTold notes that the claimant heard what became of a notice.
func (r *Repository) SetTold(id string, at, keepUntil time.Time) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().SetCopyrightNoticeTold(context.Background(), db.SetCopyrightNoticeToldParams{
		ToldAt: nullTime(&at), KeepUntil: keepUntil.UTC(), ID: id,
	})
}

// SetCourt notes that the claimant went to court, and until when the notice stays.
func (r *Repository) SetCourt(id string, at, keepUntil time.Time) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().SetCopyrightNoticeCourt(context.Background(), db.SetCopyrightNoticeCourtParams{
		CourtAt: nullTime(&at), KeepUntil: keepUntil.UTC(), ID: id,
	})
}

// DeleteExpired deletes the notices whose time is over, but none that the operator
// still has to do something about.
func (r *Repository) DeleteExpired(now time.Time) (int, error) {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	deleted, err := r.datastore.GetQueries().DeleteExpiredCopyrightNotices(context.Background(), now.UTC())
	return int(deleted), err
}

func fromRow(row db.CopyrightNotice) models.CopyrightNotice {
	return models.CopyrightNotice{
		ID:            row.ID,
		Reference:     row.Reference,
		Source:        models.CopyrightNoticeSource(row.Source),
		ReceivedAt:    row.ReceivedAt.UTC(),
		Claimant:      row.Claimant,
		ClaimantEmail: row.ClaimantEmail,
		Channel:       row.Channel,
		AccountID:     row.AccountID,
		HappenedAt:    timeOf(row.HappenedAt),
		Content:       row.Content,
		State:         models.CopyrightNoticeState(row.State),
		HandledAt:     timeOf(row.HandledAt),
		Reason:        row.Reason,
		TellClaimant:  row.TellClaimant,
		ToldAt:        timeOf(row.ToldAt),
		CourtAt:       timeOf(row.CourtAt),
		RecordID:      row.RecordID,
		KeepUntil:     row.KeepUntil.UTC(),
	}
}

func nullTime(at *time.Time) sql.NullTime {
	if at == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: at.UTC(), Valid: true}
}

func timeOf(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	at := value.Time.UTC()
	return &at
}
