package accounts

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/media"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	testPassword = "correct horse"
	testAddress  = "192.0.2.1:4000"
)

// settingUp is held while a database is made, as the migrations keep their
// state in the package.
var settingUp sync.Mutex

// testPasswordHash is made once, as that is slow on purpose.
var testPasswordHash = sync.OnceValues(func() (string, error) { return utils.HashPassword(testPassword) })

// site is the service with everything around it.
type site struct {
	*Service
	t        *testing.T
	ds       *datastore.Datastore
	config   configrepository.ConfigRepository
	pictures string
	mailbox  *mailbox
	chats    *closedChats
	users    userrepository.UserRepository
}

// closedChats remembers the tokens whose chats were closed.
type closedChats struct{ tokens []string }

func (c *closedChats) DisconnectToken(token string) { c.tokens = append(c.tokens, token) }

// newSite returns a site that can't send email.
func newSite(t *testing.T) *site {
	t.Helper()
	settingUp.Lock()
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	settingUp.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	// Each connection to a database in memory gets one of its own.
	ds.DB.SetMaxOpenConns(1)
	guard, err := botguard.New()
	if err != nil {
		t.Fatal(err)
	}
	config := configrepository.New(ds)
	pictures := filepath.Join(t.TempDir(), "media")
	s := New(Deps{
		Repository:       accountrepository.New(ds),
		UserRepository:   userrepository.New(ds),
		ConfigRepository: config,
		Guard:            guard,
		Mailer:           mailer.New(mailer.Deps{ConfigRepository: config}),
		Media:            media.New(media.Deps{Directory: pictures}),
	})
	s.wrongDelay = 0
	chats := &closedChats{}
	s.SetChat(chats)
	return &site{Service: s, t: t, ds: ds, config: config, pictures: pictures, chats: chats, users: userrepository.New(ds)}
}

// newSiteWithEmail returns a site whose emails end up in its mailbox.
func newSiteWithEmail(t *testing.T) *site {
	t.Helper()
	s := newSite(t)
	s.mailbox = newMailbox(t)
	settings := models.DefaultPlatformSettings()
	settings.SMTP = models.SMTPSettings{Host: "127.0.0.1", Port: s.mailbox.port, From: "hello@example.com", Security: models.SMTPSecurityNone}
	if err := s.config.SetPlatformSettings(settings); err != nil {
		t.Fatal(err)
	}
	return s
}

// create makes an account without the form.
func (s *site) create(username string) *models.Account {
	s.t.Helper()
	hash, err := testPasswordHash()
	if err != nil {
		s.t.Fatal(err)
	}
	email := strings.ToLower(username) + "@example.org"
	account, err := s.repository.Create(accountrepository.NewAccount{Username: username, Email: email, EmailKey: email, PasswordHash: hash})
	if err != nil {
		s.t.Fatal(err)
	}
	return account
}

func (s *site) createVerified(username string) *models.Account {
	s.t.Helper()
	account := s.create(username)
	if err := s.repository.SetEmail(account.ID, account.Email, account.Email, true); err != nil {
		s.t.Fatal(err)
	}
	account, _ = s.repository.ByID(account.ID)
	return account
}

func (s *site) signIn(login string) *SignedIn {
	s.t.Helper()
	signedIn, err := s.SignIn(request(), login, testPassword, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	return signedIn
}

func (s *site) exec(query string, args ...any) {
	s.t.Helper()
	if _, err := s.ds.DB.Exec(query, args...); err != nil {
		s.t.Fatal(err)
	}
}

// proofs solves challenges ahead, as each is only good after a while.
func (s *site) proofs(count int) func() botguard.Solution {
	s.t.Helper()
	solutions := make([]botguard.Solution, 0, count)
	for range count {
		challenge, err := s.guard.NewChallenge()
		if err != nil {
			s.t.Fatal(err)
		}
		number := 0
		for hashOfNumber(challenge.Salt, number) != challenge.Challenge {
			number++
		}
		solutions = append(solutions, botguard.Solution{Salt: challenge.Salt, Challenge: challenge.Challenge, Number: number, Signature: challenge.Signature})
	}
	time.Sleep(1600 * time.Millisecond)

	var lock sync.Mutex
	return func() botguard.Solution {
		lock.Lock()
		defer lock.Unlock()
		next := solutions[0]
		solutions = solutions[1:]
		return next
	}
}

func hashOfNumber(salt string, number int) string {
	sum := sha256.Sum256([]byte(salt + strconv.Itoa(number)))
	return hex.EncodeToString(sum[:])
}

func request(tokens ...string) *http.Request {
	return requestFrom(testAddress, tokens...)
}

func requestFrom(address string, tokens ...string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.RemoteAddr = address
	r.Header.Set("User-Agent", "a browser")
	for _, token := range tokens {
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: token})
	}
	return r
}

// from adds the cookies that a browser got when it signed in.
func (s *SignedIn) from(r *http.Request) *http.Request {
	w := httptest.NewRecorder()
	s.SetCookies(w, r)
	for _, cookie := range w.Result().Cookies() {
		r.AddCookie(cookie)
	}
	return r
}

// wrong tries a wrong password and returns the answer.
func (s *site) wrong(r *http.Request, login string, proof *botguard.Solution) error {
	_, err := s.SignIn(r, login, "wrong password", proof)
	return err
}

func wantProblem(t *testing.T, what string, err error, want *Problem) {
	t.Helper()
	var problem *Problem
	if !errors.As(err, &problem) || problem.Code != want.Code || (want.Field != "" && problem.Field != want.Field) {
		t.Errorf("%s: got %v, not %s", what, err, want.Code)
	}
}

// received is an email that arrived.
type received struct {
	to, subject, text string
}

// code returns the 6 digits in an email, or the long code for a new password.
func (r received) code() string {
	return regexp.MustCompile(`(?m) (\d{6}|[2-9A-Z]{5}-[2-9A-Z]{5})\s*$`).FindStringSubmatch(r.text)[1]
}

// mailbox is an SMTP server that takes everything.
type mailbox struct {
	port   int
	lock   sync.Mutex
	emails []received
	// refusal is the answer to a recipient, if there can't be one.
	refusal func(to string) string
}

func newMailbox(t *testing.T) *mailbox {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	m := &mailbox{port: listener.Addr().(*net.TCPAddr).Port}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go m.converse(conn)
		}
	}()
	return m
}

func (m *mailbox) converse(conn net.Conn) {
	defer conn.Close()
	lines := bufio.NewScanner(conn)
	say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	say("220 ready")
	var to string
	for lines.Scan() {
		switch line := lines.Text(); {
		case strings.HasPrefix(line, "RCPT TO:"):
			to = strings.Trim(line[len("RCPT TO:"):], "<>")
			if m.refusal != nil {
				say(m.refusal(to))
				continue
			}
			say("250 ok")
		case line == "DATA":
			say("354 go on")
			var data strings.Builder
			for lines.Scan() && lines.Text() != "." {
				data.WriteString(lines.Text() + "\r\n")
			}
			m.keep(to, data.String())
			say("250 ok")
		case line == "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func (m *mailbox) keep(to, data string) {
	message, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		return
	}
	subject, _ := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	text, _ := io.ReadAll(quotedprintable.NewReader(message.Body))
	m.lock.Lock()
	defer m.lock.Unlock()
	m.emails = append(m.emails, received{to: to, subject: subject, text: string(text)})
}

// take waits for the emails on their way and empties the mailbox.
func (s *site) take() []received {
	s.running.Wait()
	s.mailbox.lock.Lock()
	defer s.mailbox.lock.Unlock()
	emails := s.mailbox.emails
	s.mailbox.emails = nil
	return emails
}

// takeOne expects a single email to an address.
func (s *site) takeOne(to string) received {
	s.t.Helper()
	emails := s.take()
	if len(emails) != 1 || emails[0].to != to {
		s.t.Fatalf("expected one email to %s and got %+v", to, emails)
	}
	return emails[0]
}
