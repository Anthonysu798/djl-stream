package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/mailer"
)

func TestPeopleWithAnAccountAreNotDeletedAsUsers(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	settings := configrepository.New(ds)
	repository, users := accountrepository.New(ds), userrepository.New(ds)
	people := accounts.New(accounts.Deps{Repository: repository, ConfigRepository: settings, Mailer: mailer.New(mailer.Deps{ConfigRepository: settings})})
	a := &Admin{accounts: people, userRepository: users, chat: chat.New(chat.Deps{ConfigRepository: settings})}
	ada, err := repository.Create(accountrepository.NewAccount{Username: "ada", Email: "ada@example.org", EmailKey: "ada@example.org"})
	if err != nil {
		t.Fatal(err)
	}
	visitor, _, err := users.CreateAnonymousUser("visitor")
	if err != nil {
		t.Fatal(err)
	}
	message := events.UserMessageEvent{}
	message.User = users.GetUserByID(ada.UserID)
	shown, err := json.Marshal(a.withAuthors([]interface{}{message}))
	if err != nil || !strings.Contains(string(shown), `"account":{"id":"`+ada.ID+`","username":"ada"}`) {
		t.Errorf("a message of ada: %s, %v", shown, err)
	}

	post := func(handler http.HandlerFunc, body string) models.BaseAPIResponse {
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		return parseResponse(t, w)
	}

	// A name in the chat that is the username of somebody else.
	if _, err := repository.Create(accountrepository.NewAccount{Username: "victim", Email: "v@example.org", EmailKey: "v@example.org"}); err != nil {
		t.Fatal(err)
	}
	if err := users.ChangeUsername(ada.UserID, "victim"); err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	a.GetUsers(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var list struct {
		Results []struct {
			ID      string
			Account *models.UserAccount
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list.Results) != 3 {
		t.Fatalf("users = %s, %v", w.Body, err)
	}
	for _, user := range list.Results {
		switch {
		case user.ID == visitor.ID && user.Account != nil:
			t.Errorf("a visitor has the account %+v", user.Account)
		case user.ID == ada.UserID && (user.Account == nil || user.Account.ID != ada.ID || user.Account.Username != "ada"):
			t.Errorf("ada, who chats as victim, has the account %+v", user.Account)
		}
	}

	if answer := post(a.DeleteUser, `{"userId": "`+ada.UserID+`"}`); answer.Success || answer.ErrorCode != errorCodeHasAccount || !strings.Contains(answer.Message, "Accounts page") {
		t.Errorf("deleting ada: %+v", answer)
	}
	// Whoever forgets to ask is refused as well.
	if err := users.DeleteUser(ada.UserID); err == nil || users.GetUserByID(ada.UserID) == nil {
		t.Errorf("the user of an account is gone, %v", err)
	}
	if answer := post(a.DeleteUser, `{"userId": "`+visitor.ID+`"}`); !answer.Success || users.GetUserByID(visitor.ID) != nil {
		t.Errorf("deleting a visitor: %+v", answer)
	}

	if err := people.Suspend(ada, "rude"); err != nil {
		t.Fatal(err)
	}
	if answer := post(a.UpdateUserEnabled, `{"userId": "`+ada.UserID+`", "enabled": true}`); answer.Success || answer.ErrorCode != errorCodeHasAccount || users.GetUserByID(ada.UserID).IsEnabled() {
		t.Errorf("unbanning somebody who is suspended: %+v", answer)
	}
}
