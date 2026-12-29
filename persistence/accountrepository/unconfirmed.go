package accountrepository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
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
// suspended, moderate a channel, or have reports or a record are not among them.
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
	if err != nil {
		return 0, err
	}
	return int(kept), nil
}

// MoveTimeToConfirmOn gives accounts more time to confirm their address, but not
// after latest. It takes up to limit of them whose id comes after another one, and
// returns the last id that it had, or nothing at the end.
func (r *Repository) MoveTimeToConfirmOn(by time.Duration, latest time.Time, after string, limit int) (string, error) {
	var moved []string
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		moved, err = q.MoveTimeToConfirmOn(ctx, db.MoveTimeToConfirmOnParams{
			BySeconds: fmt.Sprintf("%d seconds", int64(by.Seconds())),
			Latest:    latest.UTC(),
			After:     after,
			MaxCount:  int64(limit),
		})
		return err
	})
	if err != nil || len(moved) == 0 {
		return "", err
	}
	return slices.Max(moved), nil
}

// DeleteRetiredUsers deletes up to limit chat users of accounts that were deleted
// before a time, once no message has them as its author. It returns how many there
// were.
func (r *Repository) DeleteRetiredUsers(before time.Time, limit int) (int, error) {
	var retired []string
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		retired, err = q.GetRetiredUsers(ctx, db.GetRetiredUsersParams{
			DisabledReason: sql.NullString{String: retiredUserReason, Valid: true},
			DisplayName:    retiredUserName,
			RetiredBefore:  sql.NullTime{Time: before.UTC(), Valid: true},
			MaxCount:       int64(limit),
		})
		if err != nil || len(retired) == 0 {
			return err
		}
		if err := q.DeleteTokensOfUsers(ctx, retired); err != nil {
			return err
		}
		_, err = q.DeleteUsersByID(ctx, retired)
		return err
	})
	if err != nil {
		return 0, err
	}
	return len(retired), nil
}
