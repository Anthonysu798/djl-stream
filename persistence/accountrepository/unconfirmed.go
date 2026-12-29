package accountrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
)

// ErrAccountStays is returned for an account that is not to be deleted anymore.
var ErrAccountStays = errors.New("the account stays")

// StartTimeToConfirm is for when a code was sent to the address of an account. If
// the account has to confirm it, that is until a time from now on, unless the time
// has started before.
func (r *Repository) StartTimeToConfirm(account *models.Account, until time.Time) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.StartTimeToConfirm(ctx, db.StartTimeToConfirmParams{
			ConfirmBy: sql.NullTime{Time: until.UTC(), Valid: true},
			ID:        account.ID,
			Email:     account.Email,
		})
	})
}

// StopTimeToConfirm is for when a code could not be sent. The time starts anew with
// the next one that is.
func (r *Repository) StopTimeToConfirm(account *models.Account) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.StopTimeToConfirm(ctx, db.StopTimeToConfirmParams{ID: account.ID, Email: account.Email})
	})
}

// Unconfirmed returns the ids of up to limit accounts whose address was not
// confirmed in time, those that wait for longest first. Accounts that streamed, are
// suspended, or have reports or a record are not among them.
func (r *Repository) Unconfirmed(now time.Time, limit int) ([]string, error) {
	return r.datastore.GetQueries().GetAccountsToDelete(context.Background(), db.GetAccountsToDeleteParams{
		Now:      sql.NullTime{Time: now.UTC(), Valid: true},
		MaxCount: int64(limit),
	})
}

// DeleteUnconfirmed is Delete for one of Unconfirmed. It looks again, as the person
// may have confirmed the address in the meantime, and returns ErrAccountStays then.
func (r *Repository) DeleteUnconfirmed(account *models.Account, now time.Time) (*models.Account, error) {
	return r.deleteIf(account, func(ctx context.Context, q *db.Queries) error {
		found, err := q.GetAccountsToDelete(ctx, db.GetAccountsToDeleteParams{
			Now:      sql.NullTime{Time: now.UTC(), Valid: true},
			OnlyID:   account.ID,
			MaxCount: 1,
		})
		if err == nil && len(found) == 0 {
			err = ErrAccountStays
		}
		return err
	})
}

// KeepUnconfirmed lets up to limit accounts stay although nobody confirmed their
// address, and returns how many there were.
func (r *Repository) KeepUnconfirmed(limit int) (int, error) {
	var kept int64
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		kept, err = q.KeepUnconfirmedAccounts(ctx, int64(limit))
		return err
	})
	return int(kept), err
}

// DeleteRetiredUsers deletes up to limit chat users of accounts that were deleted
// before a time, once no message has them as its author. It returns how many there
// were.
func (r *Repository) DeleteRetiredUsers(before time.Time, limit int) (int, error) {
	var deleted []string
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		deleted, err = q.DeleteRetiredUsers(ctx, db.DeleteRetiredUsersParams{
			DisabledReason: sql.NullString{String: retiredUserReason, Valid: true},
			DisplayName:    retiredUserName,
			RetiredBefore:  sql.NullTime{Time: before.UTC(), Valid: true},
			MaxCount:       int64(limit),
		})
		if err != nil || len(deleted) == 0 {
			return err
		}
		return q.DeleteTokensOfUsers(ctx, deleted)
	})
	return len(deleted), err
}
