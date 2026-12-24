package chat

import (
	"errors"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/webhooks"
)

type renameConfig struct {
	configrepository.ConfigRepository
}

func (renameConfig) GetForbiddenUsernameList() []string { return nil }

type renameUsers struct {
	userrepository.UserRepository
	user *models.User
}

func (renameUsers) IsDisplayNameAvailable(string) (bool, error) { return true, nil }
func (r renameUsers) GetUserByToken(string) *models.User        { return r.user }
func (renameUsers) ChangeUsername(string, string) error         { return errors.New("database is locked") }

func rename(user *models.User) *Client {
	s := newServer(webhooks.New(webhooks.Deps{
		GetStatus:         func() models.Status { return models.Status{} },
		ConfigRepository:  moderationTestConfig{},
		WebhookRepository: moderationTestWebhookRepository{},
	}))
	s.configRepository = renameConfig{}
	s.userRepository = renameUsers{user: user}
	client := &Client{Id: 1, server: s, send: make(chan []byte, 8), User: &models.User{ID: "user", DisplayName: "old"}}
	s.clients[client.Id] = client

	s.userNameChanged(chatClientEvent{client: client, data: []byte(`{"newName": "new"}`)})
	return client
}

// Chat events are handled in one loop for everybody, so a panic ends chat.
func TestRenameOfUnknownUserIsIgnored(t *testing.T) {
	if client := rename(nil); client.User.DisplayName != "old" {
		t.Errorf("display name = %q, want old", client.User.DisplayName)
	}
}

func TestRenameThatFailedToSaveIsNotAnnounced(t *testing.T) {
	client := rename(&models.User{ID: "user", DisplayName: "old"})

	if client.User.DisplayName != "old" {
		t.Errorf("display name = %q, want old", client.User.DisplayName)
	}
	for range len(client.send) {
		if message := string(<-client.send); strings.Contains(message, string(events.UserNameChanged)) {
			t.Errorf("the rename was announced: %s", message)
		}
	}
}
