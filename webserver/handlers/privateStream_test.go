package handlers

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/notificationsrepository"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
)

const streamPassword = "a family password"

func newPrivateHandlers(t *testing.T) *Handlers {
	t.Helper()
	repository := testHandlers.configRepository
	t.Cleanup(func() { _ = repository.SetPrivateStream(models.PrivateStream{}) })
	private := privatestream.New(privatestream.Deps{
		ConfigRepository: repository,
		HasAdminSession:  func(*http.Request) bool { return false },
	})
	on, password := true, streamPassword
	if err := private.Update(privatestream.Change{Enabled: &on, Password: &password}); err != nil {
		t.Fatal(err)
	}
	return &Handlers{configRepository: repository, privateStream: private}
}

func sendSignIn(h *Handlers, host, body string, header map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/access", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for name, value := range header {
		r.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	h.SignInToStream(w, r)
	return w
}

// Another website must not be able to spend the guesses of whoever visits it.
func TestSignInRefusesOtherWebsites(t *testing.T) {
	h := newPrivateHandlers(t)
	if err := h.configRepository.SetServerURL("https://live.example.org"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.configRepository.SetServerURL("") })

	const host = "stream.example.org"
	tests := []struct {
		name   string
		header map[string]string
		want   int
	}{
		{"a client that is no browser", nil, http.StatusOK},
		{"the page", map[string]string{"Origin": "https://" + host, "Sec-Fetch-Site": "same-origin"}, http.StatusOK},
		{"the page over http", map[string]string{"Origin": "http://" + host}, http.StatusOK},
		{"the page behind a proxy that changes the host", map[string]string{"Origin": "https://live.example.org"}, http.StatusOK},
		{"with a charset", map[string]string{"Content-Type": "application/json; charset=utf-8"}, http.StatusOK},
		{"another site", map[string]string{"Origin": "https://evil.test", "Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"a sibling domain", map[string]string{"Origin": "https://blog.example.org", "Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		{"another site over http", map[string]string{"Origin": "http://evil.test"}, http.StatusForbidden},
		{"another port", map[string]string{"Origin": "http://" + host + ":81"}, http.StatusForbidden},
		{"a page that hides its site", map[string]string{"Origin": "null"}, http.StatusForbidden},
		{"no origin, but the browser tells", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"a form", map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, http.StatusUnsupportedMediaType},
		{"text, which a site may send without asking", map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{"no type", map[string]string{"Content-Type": ""}, http.StatusUnsupportedMediaType},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := sendSignIn(h, host, `{"password":"`+streamPassword+`"}`, tc.header)
			if w.Code != tc.want {
				t.Errorf("got %d, want %d", w.Code, tc.want)
			}
			if gotIn := w.Header().Get("Set-Cookie") != ""; gotIn != (tc.want == http.StatusOK) {
				t.Errorf("signed in: %v", gotIn)
			}
		})
	}
}

// Whoever subscribes as a guest hears of the stream only as long as the link.
func TestNotificationsRememberHowTheVisitorGotIn(t *testing.T) {
	h := newPrivateHandlers(t)
	if err := h.privateStream.MakeGuestLink(); err != nil {
		t.Fatal(err)
	}
	guest := sendSignIn(h, "x", `{"guestKey":"`+h.privateStream.Settings().GuestKey+`"}`, nil).Result().Cookies()
	family := sendSignIn(h, "x", `{"password":"`+streamPassword+`"}`, nil).Result().Cookies()

	for name, tc := range map[string]struct {
		cookies []*http.Cookie
		want    string
	}{
		"guest":         {guest, models.GuestSessionPrefix},
		"family":        {family, privatestream.PasswordSession},
		"the admin":     {nil, ""},
		"guest, family": {append(guest, family...), privatestream.PasswordSession},
	} {
		repo := &notificationRepositoryStub{}
		h.notificationsRepository = repo
		destination := `{"endpoint":"https://93.184.216.34/push","keys":{"auth":"auth","p256dh":"key"}}`
		r := httptest.NewRequest(http.MethodPost, "/api/notifications/register",
			strings.NewReader(`{"channel":"`+notificationsrepository.BrowserPushNotification+`","destination":`+strconv.Quote(destination)+`}`))
		for _, cookie := range tc.cookies {
			r.AddCookie(cookie)
		}
		h.RegisterForLiveNotifications(models.User{}, httptest.NewRecorder(), r)
		if repo.addedDestination == "" || !strings.HasPrefix(repo.addedSession, tc.want) || (tc.want == "") != (repo.addedSession == "") {
			t.Errorf("%s is remembered as %q, want %q", name, repo.addedSession, tc.want)
		}
	}
}
