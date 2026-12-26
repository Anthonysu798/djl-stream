package accountrepository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

// maxSessionsPerAccount bounds how many browsers are remembered.
const maxSessionsPerAccount = 100

// Reasons for not storing or returning a session.
var (
	// ErrSessionNotFound is returned for a session that has ended.
	ErrSessionNotFound = errors.New("there is no such session")
	// ErrPasswordChanged is returned when the password that somebody signed in
	// with was replaced in the meantime.
	ErrPasswordChanged = errors.New("the password has changed")
)

// CreateSession stores a session for the browser that holds the token with this
// hash. ID and ChatToken are filled in. passwordHash is that of the password it
// was given for: one that has been replaced since must not start a session.
func (r *Repository) CreateSession(session models.AccountSession, tokenHash, passwordHash string) (*models.AccountSession, error) {
	var err error
	if session.ChatToken, err = utils.GenerateAccessToken(); err != nil {
		return nil, err
	}
	session.ID = newID()
	err = r.change(func(ctx context.Context, q *db.Queries) error {
		account, err := q.GetAccountByID(ctx, session.AccountID)
		if err != nil {
			return notFound(err)
		}
		if account.PasswordHash != passwordHash {
			return ErrPasswordChanged
		}
		return firstError(
			q.AddAccessTokenForUser(ctx, db.AddAccessTokenForUserParams{Token: session.ChatToken, UserID: account.UserID}),
			q.CreateAccountSession(ctx, db.CreateAccountSessionParams{
				ID:         session.ID,
				TokenHash:  tokenHash,
				AccountID:  session.AccountID,
				ChatToken:  session.ChatToken,
				CreatedAt:  session.CreatedAt,
				LastSeenAt: session.LastSeenAt,
				ExpiresAt:  session.ExpiresAt,
				UserAgent:  session.UserAgent,
				IpAddress:  session.IPAddress,
			}),
		)
	})
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// SessionByToken returns ErrSessionNotFound when nobody holds the token. The
// session may have expired.
func (r *Repository) SessionByToken(tokenHash string) (*models.AccountSession, *models.Account, error) {
	row, err := r.datastore.GetQueries().GetAccountSessionByToken(context.Background(), tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	session := toSession(row.AccountSession)
	return &session, toAccount(row.Account), nil
}

// TouchSession remembers that a session was used.
func (r *Repository) TouchSession(session *models.AccountSession) error {
	return r.change(func(ctx context.Context, q *db.Queries) error {
		return q.TouchAccountSession(ctx, db.TouchAccountSessionParams{
			LastSeenAt: session.LastSeenAt,
			ExpiresAt:  session.ExpiresAt,
			IpAddress:  session.IPAddress,
			ID:         session.ID,
		})
	})
}

// Sessions returns the sessions of an account that have not expired, the one
// used last first.
func (r *Repository) Sessions(accountID string) ([]models.AccountSession, error) {
	rows, err := r.datastore.GetQueries().GetAccountSessions(context.Background(), db.GetAccountSessionsParams{
		AccountID: accountID,
		ExpiresAt: time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	sessions := make([]models.AccountSession, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, toSession(row))
	}
	return sessions, nil
}

// ChatToken returns the token that a session chats with. It makes another one
// when the token was given to somebody else, which the ways to sign in to the
// server's own chat do.
func (r *Repository) ChatToken(account *models.Account, session *models.AccountSession) (string, error) {
	params := db.CountChatTokensOfParams{Token: session.ChatToken, UserID: account.UserID}
	if count, err := r.datastore.GetQueries().CountChatTokensOf(context.Background(), params); err != nil || count > 0 {
		return session.ChatToken, err
	}

	token, err := utils.GenerateAccessToken()
	if err != nil {
		return "", err
	}
	return token, r.change(func(ctx context.Context, q *db.Queries) error {
		return firstError(
			q.AddAccessTokenForUser(ctx, db.AddAccessTokenForUserParams{Token: token, UserID: account.UserID}),
			q.SetAccountSessionChatToken(ctx, db.SetAccountSessionChatTokenParams{ChatToken: token, ID: session.ID}),
		)
	})
}

// end ends sessions and voids the chat tokens they had, which it returns.
func (r *Repository) end(sessions func(context.Context, *db.Queries) ([]string, error)) ([]string, error) {
	var chatTokens []string
	err := r.change(func(ctx context.Context, q *db.Queries) error {
		var err error
		if chatTokens, err = sessions(ctx, q); err != nil {
			return err
		}
		for _, token := range chatTokens {
			if err := q.DeleteChatToken(ctx, token); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return chatTokens, nil
}

// EndSession ends one session of an account. Like the methods below, it returns
// the chat tokens that are void now.
func (r *Repository) EndSession(account *models.Account, sessionID string) ([]string, error) {
	return r.end(func(ctx context.Context, q *db.Queries) ([]string, error) {
		ended, err := q.DeleteAccountSession(ctx, db.DeleteAccountSessionParams{ID: sessionID, AccountID: account.ID})
		if err == nil && len(ended) == 0 {
			err = ErrSessionNotFound
		}
		return ended, err
	})
}

// EndSessionByToken ends the session of a browser that signs out.
func (r *Repository) EndSessionByToken(tokenHash string) ([]string, error) {
	return r.end(func(ctx context.Context, q *db.Queries) ([]string, error) {
		return q.DeleteAccountSessionByToken(ctx, tokenHash)
	})
}

// EndOtherSessions ends every session of an account but one.
func (r *Repository) EndOtherSessions(account *models.Account, keepSessionID string) ([]string, error) {
	return r.end(func(ctx context.Context, q *db.Queries) ([]string, error) {
		return q.DeleteOtherAccountSessions(ctx, db.DeleteOtherAccountSessionsParams{AccountID: account.ID, KeepID: keepSessionID})
	})
}

// EndSurplusSessions ends those that were quiet for longest once an account has
// too many.
func (r *Repository) EndSurplusSessions(accountID string) ([]string, error) {
	return r.end(func(ctx context.Context, q *db.Queries) ([]string, error) {
		return q.TrimAccountSessions(ctx, db.TrimAccountSessionsParams{AccountID: accountID, Keep: maxSessionsPerAccount})
	})
}

// EndExpiredSessions ends the sessions that nobody used for too long.
func (r *Repository) EndExpiredSessions(now time.Time) ([]string, error) {
	return r.end(func(ctx context.Context, q *db.Queries) ([]string, error) {
		return q.DeleteExpiredAccountSessions(ctx, now.UTC())
	})
}

func toSession(row db.AccountSession) models.AccountSession {
	return models.AccountSession{
		ID:         row.ID,
		AccountID:  row.AccountID,
		ChatToken:  row.ChatToken,
		CreatedAt:  row.CreatedAt,
		LastSeenAt: row.LastSeenAt,
		ExpiresAt:  row.ExpiresAt,
		UserAgent:  row.UserAgent,
		IPAddress:  row.IpAddress,
	}
}
