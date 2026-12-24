package admin

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

func TestBanIPAddressRejectsInvalidValue(t *testing.T) {
	handler := &Admin{}
	for _, body := range []string{
		`{"value": "not-an-ip"}`,
		`{"value": true}`,
		`{"value": 123}`,
		`{"value": ["127.0.0.1"]}`,
	} {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			rr := httptest.NewRecorder()

			handler.BanIPAddress(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("body %s: got status %d, want %d", body, rr.Code, http.StatusBadRequest)
			}
		})
	}
}

// usersByID stands in for the user repository and records what was changed.
type usersByID struct {
	userrepository.UserRepository
	users   map[string]*models.User
	changed []string
}

func (r *usersByID) GetUserByID(id string) *models.User { return r.users[id] }

func (r *usersByID) SetEnabled(id string, enabled bool, _ string) error {
	r.changed = append(r.changed, fmt.Sprintf("%s enabled=%t", id, enabled))
	return nil
}

func (r *usersByID) SetModerator(id string, isModerator bool) error {
	r.changed = append(r.changed, fmt.Sprintf("%s moderator=%t", id, isModerator))
	return nil
}

func (r *usersByID) SetTimeout(id string, until *time.Time) error {
	minutes := 0.0
	if until != nil {
		minutes = math.Round(time.Until(*until).Minutes())
	}
	r.changed = append(r.changed, fmt.Sprintf("%s timeout=%g", id, minutes))
	return nil
}

func (r *usersByID) GetUserByToken(string) *models.User { return r.users["moderator"] }

type noMessages struct {
	chatmessagerepository.ChatMessageRepository
}

func (noMessages) GetMessageIdsForUserID(string) ([]string, error) { return nil, nil }

func newUserAdmin() (*Admin, *usersByID, *middleware.Middleware) {
	disabled := time.Now()
	users := &usersByID{users: map[string]*models.User{
		"moderator": {ID: "moderator", Scopes: []string{models.ModeratorScopeKey}},
		"colleague": {ID: "colleague", Scopes: []string{models.ModeratorScopeKey}},
		"visitor":   {ID: "visitor"},
		"banned":    {ID: "banned", DisabledAt: &disabled},
		"bot":       {ID: "bot", IsBot: true},
	}}
	handler := &Admin{
		userRepository:        users,
		chatMessageRepository: noMessages{},
		chat:                  chat.New(chat.Deps{}),
	}
	return handler, users, middleware.New(middleware.Deps{UserRepository: users})
}

func TestWhatModeratorsMayDoToUsers(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		byModerator bool
		want        string
	}{
		{"moderator blocks a visitor", `{"userId":"visitor","enabled":false}`, true, "visitor enabled=false"},
		{"moderator lifts a ban", `{"userId":"banned","enabled":true}`, true, ""},
		{"moderator blocks another moderator", `{"userId":"colleague","enabled":false}`, true, ""},
		{"admin lifts a ban", `{"userId":"banned","enabled":true}`, false, "banned enabled=true"},
		{"admin blocks a moderator", `{"userId":"colleague","enabled":false}`, false, "colleague enabled=false"},
		{"nobody has this id", `{"userId":"missing","enabled":false}`, false, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, users, mw := newUserAdmin()
			serve := handler.UpdateUserEnabled
			if test.byModerator {
				serve = mw.RequireUserModerationScopeAccesstoken(handler.UpdateUserEnabled)
			}

			rec := httptest.NewRecorder()
			serve(rec, httptest.NewRequest(http.MethodPost, "/?accessToken=token", strings.NewReader(test.body)))

			if got := strings.Join(users.changed, ", "); got != test.want {
				t.Errorf("changed %q, want %q (%d %s)", got, test.want, rec.Code, rec.Body)
			}
			if ok := rec.Code == http.StatusOK; ok != (test.want != "") {
				t.Errorf("status = %d: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestWhoCanBeTimedOut(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		byModerator bool
		want        string
	}{
		{"moderator times out a visitor", `{"userId":"visitor","minutes":10}`, true, "visitor timeout=10"},
		{"moderator ends a timeout", `{"userId":"visitor","minutes":0}`, true, "visitor timeout=0"},
		{"moderator times out another moderator", `{"userId":"colleague","minutes":1}`, true, ""},
		{"moderator ends their own timeout", `{"userId":"moderator","minutes":0}`, true, ""},
		{"moderator times out a bot", `{"userId":"bot","minutes":1}`, true, ""},
		{"admin times out a visitor", `{"userId":"visitor","minutes":60}`, false, "visitor timeout=60"},
		{"admin times out a moderator", `{"userId":"colleague","minutes":1}`, false, "colleague timeout=1"},
		{"admin times out a bot", `{"userId":"bot","minutes":1}`, false, ""},
		{"nobody has this id", `{"userId":"missing","minutes":1}`, false, ""},
		{"any other length", `{"userId":"visitor","minutes":525600}`, true, ""},
		{"a negative length", `{"userId":"visitor","minutes":-1}`, false, ""},
		{"no length", `{"userId":"visitor"}`, false, ""},
		{"no user", `{"minutes":1}`, false, ""},
		{"not JSON", `minutes`, false, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, users, mw := newUserAdmin()
			serve := handler.UpdateUserTimeout
			if test.byModerator {
				serve = mw.RequireUserModerationScopeAccesstoken(handler.UpdateUserTimeout)
			}

			rec := httptest.NewRecorder()
			serve(rec, httptest.NewRequest(http.MethodPost, "/?accessToken=token", strings.NewReader(test.body)))

			if got := strings.Join(users.changed, ", "); got != test.want {
				t.Errorf("changed %q, want %q (%d %s)", got, test.want, rec.Code, rec.Body)
			}
			if ok := rec.Code == http.StatusOK; ok != (test.want != "") {
				t.Errorf("status = %d: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestIncompleteUserRequestsAreTurnedDown(t *testing.T) {
	for _, body := range []string{`{}`, `{"userId":"visitor"}`, `{"isModerator":true}`, `{"userId":"missing","isModerator":false}`} {
		handler, users, _ := newUserAdmin()
		rec := httptest.NewRecorder()
		handler.UpdateUserModerator(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest || len(users.changed) != 0 {
			t.Errorf("%s: status = %d, changed %v", body, rec.Code, users.changed)
		}
	}

	rec := httptest.NewRecorder()
	(&Admin{}).UnBanIPAddress(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"value":1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("lifting a ban without an address: status = %d", rec.Code)
	}
}
