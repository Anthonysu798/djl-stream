package accounts

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// sessionLifetime is how long a browser stays signed in without a visit.
	sessionLifetime = 30 * 24 * time.Hour

	// touchInterval keeps a visit from writing to the database all the time.
	touchInterval = 5 * time.Minute

	// cleanInterval is how often expired sessions and codes are deleted.
	cleanInterval = time.Hour
	// expiredCodesKept is how long somebody with an old code is told that it is
	// too old, and not that it is wrong.
	expiredCodesKept = 24 * time.Hour
)

// Chat has connections that were opened with the token of a session.
type Chat interface {
	// DisconnectToken closes them.
	DisconnectToken(token string)
}

// SignedIn is a new session. Token is for the browser alone.
type SignedIn struct {
	Account *models.Account
	Session *models.AccountSession
	Token   string
	// device is what the browser is known by from now on.
	device string
}

// Start deletes what has expired, from now on until ctx ends.
func (s *Service) Start(ctx context.Context) error {
	s.hidePictures()
	s.clean()
	s.cleanRecords()
	context.AfterFunc(ctx, utils.RunEvery(cleanInterval, s.clean))
	context.AfterFunc(ctx, utils.RunEvery(cleanRecordsInterval, s.cleanRecords))
	return nil
}

// Authenticate returns who sent a request, or nil for a guest. A suspended
// account counts as a guest.
func (s *Service) Authenticate(r *http.Request) (*models.Account, *models.AccountSession) {
	account, session, _ := s.find(r)
	return account, session
}

// Renew is Authenticate, and also makes the browser keep its cookie for as long
// as the session lasts from now on.
func (s *Service) Renew(w http.ResponseWriter, r *http.Request) (*models.Account, *models.AccountSession) {
	account, session, token := s.find(r)
	if account != nil {
		setSessionCookie(w, r, token)
	}
	return account, session
}

// find looks up the session of a request. It always asks the database, which
// takes no time with an index, so that a session that was ended is over.
//
// A browser keeps one session. When it sends those of two people, somebody on a
// sibling domain planted one over http, and nobody is signed in rather than the
// wrong one.
func (s *Service) find(r *http.Request) (*models.Account, *models.AccountSession, string) {
	var account *models.Account
	var session *models.AccountSession
	token := ""
	for _, cookie := range cookiesOf(r, SessionCookie) {
		foundAccount, foundSession := s.lookUp(cookie)
		if foundAccount == nil {
			continue
		}
		if account != nil && foundAccount.ID != account.ID {
			log.Warnln("A browser sent the sessions of two accounts, so it counts as signed out. Set up HTTPS and the server URL to keep other sites from setting cookies here.")
			return nil, nil, ""
		}
		if account == nil {
			account, session, token = foundAccount, foundSession, cookie
		}
	}
	if account != nil {
		s.touch(r, session, time.Now().UTC())
	}
	return account, session, token
}

// lookUp returns whose session a token opens, or nothing.
func (s *Service) lookUp(token string) (*models.Account, *models.AccountSession) {
	session, account, err := s.repository.SessionByToken(hashOf(token))
	if err != nil {
		if !errors.Is(err, accountrepository.ErrSessionNotFound) {
			log.Errorln("unable to look up a session:", err)
		}
		return nil, nil
	}
	if account.SuspendedAt != nil || !time.Now().UTC().Before(session.ExpiresAt) {
		return nil, nil
	}
	return account, session
}

// touch extends a session that is in use.
func (s *Service) touch(r *http.Request, session *models.AccountSession, now time.Time) {
	if now.Sub(session.LastSeenAt) < touchInterval {
		return
	}
	session.LastSeenAt = now
	session.ExpiresAt = now.Add(sessionLifetime)
	session.IPAddress = utils.GetIPAddressFromRequest(r)
	if err := s.repository.TouchSession(session); err != nil {
		log.Errorln("unable to extend a session:", err)
	}
}

// startSession signs in the browser that sent a request. The session that it had
// before is over.
func (s *Service) startSession(r *http.Request, account *models.Account, passwordHash string) (*SignedIn, error) {
	s.endBrowser(r)

	token := rand.Text()
	now := time.Now().UTC()
	session, err := s.repository.CreateSession(models.AccountSession{
		AccountID:  account.ID,
		CreatedAt:  now,
		LastSeenAt: now,
		ExpiresAt:  now.Add(sessionLifetime),
		UserAgent:  shorten(cleanText(r.UserAgent(), false), maxUserAgentRunes),
		IPAddress:  utils.GetIPAddressFromRequest(r),
	}, hashOf(token), passwordHash)
	if err != nil {
		return nil, asProblem(err)
	}
	if err := s.closeChats(s.repository.EndSurplusSessions(account.ID)); err != nil {
		log.Errorln("unable to end the oldest sessions:", err)
	}
	return &SignedIn{Account: account, Session: session, Token: token, device: s.newDevice(account, passwordHash)}, nil
}

// endBrowser ends the session of the browser that sent a request.
func (s *Service) endBrowser(r *http.Request) {
	for _, token := range cookiesOf(r, SessionCookie) {
		if err := s.closeChats(s.repository.EndSessionByToken(hashOf(token))); err != nil {
			log.Errorln("unable to end a session:", err)
		}
	}
}

// closeChats closes the chats of sessions that have ended. It takes what the
// repository returns when it ends some.
func (s *Service) closeChats(chatTokens []string, err error) error {
	if err != nil {
		return asProblem(err)
	}
	if s.chat != nil {
		for _, token := range chatTokens {
			s.chat.DisconnectToken(token)
		}
	}
	return nil
}

// ChatAccessToken returns the token that opens the chat socket for a session. It
// is over when the session is.
func (s *Service) ChatAccessToken(account *models.Account, session *models.AccountSession) (string, error) {
	return s.repository.ChatToken(account, session)
}

// Sessions returns the browsers that an account is signed in with.
func (s *Service) Sessions(account *models.Account) ([]models.AccountSession, error) {
	return s.repository.Sessions(account.ID)
}

// EndSession signs one browser out.
func (s *Service) EndSession(account *models.Account, sessionID string) error {
	return s.closeChats(s.repository.EndSession(account, sessionID))
}

// EndOtherSessions signs every browser out except the one with this session.
func (s *Service) EndOtherSessions(account *models.Account, session *models.AccountSession) error {
	return s.closeChats(s.repository.EndOtherSessions(account, session.ID))
}

// clean deletes what has expired.
func (s *Service) clean() {
	now := time.Now()
	if err := s.closeChats(s.repository.EndExpiredSessions(now)); err != nil {
		log.Errorln("unable to end expired sessions:", err)
	}
	if err := s.repository.DeleteExpiredCodes(now.Add(-expiredCodesKept)); err != nil {
		log.Errorln("unable to delete expired codes:", err)
	}
}
