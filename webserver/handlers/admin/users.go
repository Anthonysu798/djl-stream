package admin

// this is endpoint logic

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// defaultUserPageSize is used when a caller doesn't provide a page limit.
const defaultUserPageSize = 50

// maxUserPageSize is the most users of one answer.
const maxUserPageSize = 500

// GetUsers returns a paginated, optionally name-filtered list of every user
// (chat viewers, authenticated/plugin users, and API integrations) for the
// admin user-management page.
func (a *Admin) GetUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	offset, _ := strconv.Atoi(query.Get("offset"))
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 {
		limit = defaultUserPageSize
	}
	limit = min(limit, maxUserPageSize)
	search := query.Get("search")
	status := query.Get("status")

	// Only "asc" (oldest first) flips the ordering; everything else, including
	// an empty value, keeps the default newest-first sort.
	sort := query.Get("sort")
	if sort != "asc" {
		sort = "desc"
	}

	users, total, err := a.userRepository.GetUsersPaginated(offset, limit, search, status, sort)
	if err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	response := struct {
		Total   int                              `json:"total"`
		Results []*models.UserWithDisabledReason `json:"results"`
	}{
		Total:   total,
		Results: a.withModerationDetails(users),
	}

	webutils.WriteResponse(w, response)
}

// withModerationDetails adds what only the admin gets to see of some users.
func (a *Admin) withModerationDetails(users []*models.User) []*models.UserWithDisabledReason {
	detailed := models.UsersWithDisabledReasonsFrom(users)
	accounts := a.accountsOf(users)
	for _, user := range detailed {
		if user == nil {
			continue
		}
		if account, ok := accounts[user.ID]; ok {
			user.Account = &account
		}
	}
	return detailed
}

// accountsOf looks up who some chat users are, by the id of the user.
func (a *Admin) accountsOf(users []*models.User) map[string]models.UserAccount {
	ids := make([]string, 0, len(users))
	for _, user := range users {
		if user != nil {
			ids = append(ids, user.ID)
		}
	}
	accounts, err := a.accounts.OfUsers(ids)
	if err != nil {
		// The list is still of use, and deleting somebody checks it again.
		log.Errorln("unable to look up the accounts of chat users:", err)
	}
	return accounts
}

// errorCodeHasAccount is for what can only be done to the account of a user.
const errorCodeHasAccount = "has_account"

// DeleteUser permanently removes a user and all of their data. This is
// irreversible, unlike disabling a user (a reversible ban). Any live chat
// connections for the user are dropped first.
//
// Somebody with an account can't be deleted here, because the account would never
// be able to chat again.
func (a *Admin) DeleteUser(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	decoder := json.NewDecoder(r.Body)
	var request generated.DeleteUserJSONBody
	if err := decoder.Decode(&request); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	if request.UserId == nil || *request.UserId == "" {
		webutils.WriteSimpleResponse(w, false, "must provide userId")
		return
	}

	refuse := func() {
		webutils.WriteSimpleResponseWithCode(w, false, "This person has an account. Suspend or delete it on the Accounts page.", errorCodeHasAccount)
	}
	if _, err := a.accounts.AccountByUserID(*request.UserId); err == nil {
		refuse()
		return
	} else if !errors.Is(err, models.ErrAccountNotFound) {
		log.Errorln("unable to look up the account of a chat user:", err)
		webutils.WriteSimpleResponse(w, false, "unable to look up the account of this user")
		return
	}

	// Drop any live connections before removing the identity.
	if clients, err := a.chat.GetClientsForUser(*request.UserId); err == nil && len(clients) > 0 {
		a.chat.DisconnectClients(clients)
	}

	if err := a.userRepository.DeleteUser(*request.UserId); errors.Is(err, userrepository.ErrUserHasAccount) {
		refuse()
		return
	} else if err != nil {
		log.Errorln("error deleting user", err)
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	webutils.WriteSimpleResponse(w, true, "user deleted")
}
