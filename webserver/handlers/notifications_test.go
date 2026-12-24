package handlers

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	notificationsrepo "github.com/Anthonysu798/djl-stream/persistence/notificationsrepository"
)

type notificationRepositoryStub struct {
	addedChannel     string
	addedDestination string
	addedSession     string
}

func (r *notificationRepositoryStub) AddNotification(channel, destination, session string) error {
	r.addedSession = session
	r.addedChannel = channel
	r.addedDestination = destination
	return nil
}

func (*notificationRepositoryStub) RemoveNotificationForChannel(string, string) error {
	return nil
}

func (*notificationRepositoryStub) GetNotificationDestinationsForChannel(string) ([]string, error) {
	return nil, nil
}

func (*notificationRepositoryStub) Setup() {}

func TestRegisterForLiveNotificationsValidatesBrowserEndpoint(t *testing.T) {
	tests := []struct {
		name        string
		destination string
		wantStored  bool
	}{
		{
			name:        "public HTTPS endpoint",
			destination: `{"endpoint":"https://93.184.216.34/push","keys":{"auth":"auth","p256dh":"key"}}`,
			wantStored:  true,
		},
		{
			name:        "loopback endpoint",
			destination: `{"endpoint":"https://127.0.0.1/push"}`,
		},
		{
			name:        "link local endpoint",
			destination: `{"endpoint":"https://169.254.169.254/latest"}`,
		},
		{
			name:        "plain HTTP endpoint",
			destination: `{"endpoint":"http://93.184.216.34/push"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &notificationRepositoryStub{}
			h := newPrivateHandlers(t)
			h.notificationsRepository = repo
			body := `{"channel":"` + notificationsrepo.BrowserPushNotification + `","destination":` + strconv.Quote(test.destination) + `}`
			req := httptest.NewRequest(http.MethodPost, "/api/notifications/register", strings.NewReader(body))
			req.Header.Set("X-Test-Admin", "1")
			rec := httptest.NewRecorder()

			h.RegisterForLiveNotifications(models.User{}, rec, req)

			stored := repo.addedDestination != ""
			if stored != test.wantStored {
				t.Fatalf("stored = %v, want %v, response = %s", stored, test.wantStored, rec.Body.String())
			}
		})
	}
}
