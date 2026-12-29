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
// the account has to confirm it, there is some time for that from now on, unless it
// has started before. All addresses it had in turn get no more than altogether.
func (r *Repository) StartTimeToConfirm(account *models.Account, within, altogether time.Duration) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.StartTimeToConfirm(ctx, db.StartTimeToConfirmParams{
			Within:     int64(within.Seconds()),
			Altogether: int64(altogether.Seconds()),
			ID:         account.ID,
			Email:      account.Email,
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

// SiteTime returns for how long the site has been on.
func (r *Repository) SiteTime() (time.Duration, error) {
	seconds, err := r.datastore.GetQueries().GetSiteTime(context.Background())
	return time.Duration(seconds) * time.Second, err
}

// Unconfirmed returns the ids of up to limit accounts whose address was not
// confirmed in time, those that wait for longest first. Accounts that streamed, are
// suspended, moderate a channel, or have reports or a record are not among them.
func (r *Repository) Unconfirmed(siteTime time.Duration, limit int) ([]string, error) {
	return r.datastore.GetQueries().GetAccountsToDelete(context.Background(), db.GetAccountsToDeleteParams{
		Now:      sql.NullInt64{Int64: int64(siteTime.Seconds()), Valid: true},
		MaxCount: int64(limit),
	})
}

// DeleteUnconfirmed is Delete for one of Unconfirmed. It looks again, as the person
// may have confirmed the address in the meantime, and returns ErrAccountStays then.
func (r *Repository) DeleteUnconfirmed(account *models.Account, siteTime time.Duration) (*models.Account, error) {
	return r.deleteIf(account, func(ctx context.Context, q *db.Queries) error {
		found, err := q.GetAccountsToDelete(ctx, db.GetAccountsToDeleteParams{
			Now:      sql.NullInt64{Int64: int64(siteTime.Seconds()), Valid: true},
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
