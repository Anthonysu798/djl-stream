package accountrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
)

// CodePurpose is what a code that was sent by email is for. An account has one
// code of each.
type CodePurpose string

// The purposes.
const (
	// CodeVerify proves the address that the account has.
	CodeVerify CodePurpose = "verify"
	// CodeChangeEmail proves the address that the account will have.
	CodeChangeEmail CodePurpose = "change_email"
	// CodeResetPassword allows a new password.
	CodeResetPassword CodePurpose = "reset_password"
)

// Reasons for not storing or returning a code.
var (
	ErrCodeNotFound = errors.New("there is no such code")
	ErrCodeTooSoon  = errors.New("the code before is too new to replace it")
)

// Code is a code that was sent by email.
type Code struct {
	AccountID string
	Purpose   CodePurpose
	Hash      string
	// Email is where it was sent.
	Email     string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SaveCode replaces the code of the same purpose, but not when that is newer
// than minimumAge.
func (r *Repository) SaveCode(code Code, minimumAge time.Duration) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		before, err := q.GetAccountCode(ctx, db.GetAccountCodeParams{AccountID: code.AccountID, Purpose: string(code.Purpose)})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && code.CreatedAt.Sub(before.CreatedAt) < minimumAge {
			return ErrCodeTooSoon
		}
		return q.SaveAccountCode(ctx, db.SaveAccountCodeParams{
			AccountID: code.AccountID,
			Purpose:   string(code.Purpose),
			CodeHash:  code.Hash,
			Email:     code.Email,
			CreatedAt: code.CreatedAt.UTC(),
			ExpiresAt: code.ExpiresAt.UTC(),
		})
	})
}

// Code returns ErrCodeNotFound when there is none.
func (r *Repository) Code(accountID string, purpose CodePurpose) (*Code, error) {
	row, err := r.datastore.GetQueries().GetAccountCode(context.Background(), db.GetAccountCodeParams{
		AccountID: accountID,
		Purpose:   string(purpose),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCodeNotFound
	}
	if err != nil {
		return nil, err
	}
	return &Code{
		AccountID: row.AccountID,
		Purpose:   CodePurpose(row.Purpose),
		Hash:      row.CodeHash,
		Email:     row.Email,
		CreatedAt: row.CreatedAt,
		ExpiresAt: row.ExpiresAt,
	}, nil
}

// CountCodeAttempt records that somebody tried a code, and reports whether they
// may. Counting comes before the answer, so that tries sent at the same moment
// don't get past the limit.
func (r *Repository) CountCodeAttempt(code *Code, limit int) (bool, error) {
	counted := int64(0)
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		counted, err = q.CountAccountCodeAttempt(ctx, db.CountAccountCodeAttemptParams{
			AccountID:   code.AccountID,
			Purpose:     string(code.Purpose),
			CodeHash:    code.Hash,
			MaxAttempts: int64(limit),
		})
		return err
	})
	return counted > 0, err
}

// UseCode deletes a code and reports whether it was still there, so that it
// works once.
func (r *Repository) UseCode(code *Code) (bool, error) {
	used := int64(0)
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		used, err = q.DeleteAccountCode(ctx, db.DeleteAccountCodeParams{AccountID: code.AccountID, Purpose: string(code.Purpose)})
		return err
	})
	return used > 0, err
}

// DeleteExpiredCodes forgets the codes that ended before a time.
func (r *Repository) DeleteExpiredCodes(before time.Time) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.DeleteExpiredAccountCodes(ctx, before.UTC())
	})
}
