package indieauth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	ia "github.com/Anthonysu798/djl-stream/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/utils"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// Handler bundles the dependencies the IndieAuth handlers need.
type Handler struct {
	chat           *chat.Service
	userRepository userrepository.UserRepository
	indieAuth      *ia.Service
	// signIns limits how many sign-ins one address can start. Each makes this
	// server fetch a page of the visitor's choice.
	signIns *utils.RateLimiter
}

const (
	signInsPerAddress = 20
	// sharedSignIns is for all visitors together when the server can't tell
	// them apart, see utils.RateLimitKey.
	sharedSignIns = 300
	signInPeriod  = 10 * time.Minute
)

// Deps lists the dependencies of the IndieAuth Handler.
type Deps struct {
	Chat           *chat.Service
	UserRepository userrepository.UserRepository
	IndieAuth      *ia.Service
}

// New constructs the Handler.
func New(deps Deps) *Handler {
	return &Handler{
		chat:           deps.Chat,
		userRepository: deps.UserRepository,
		indieAuth:      deps.IndieAuth,
		signIns:        utils.NewRateLimiter(signInsPerAddress, sharedSignIns, signInPeriod),
	}
}

// StartAuthFlow will begin the IndieAuth flow for the current user.
func (h *Handler) StartAuthFlow(u models.User, w http.ResponseWriter, r *http.Request) {
	if hasAccount, err := h.userRepository.HasAccount(u.ID); err != nil || hasAccount {
		if err == nil {
			err = userrepository.ErrHasAccount
		}
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	type request struct {
		AuthHost string `json:"authHost"`
	}

	type response struct {
		Redirect string `json:"redirect"`
	}

	var authRequest request
	p, err := io.ReadAll(r.Body)
	if err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	if err := json.Unmarshal(p, &authRequest); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	if !h.signIns.Allow(utils.RateLimitKey(r)) {
		webutils.WriteTooManyRequests(w)
		return
	}

	accessToken := r.URL.Query().Get("accessToken")

	redirectURL, err := h.indieAuth.StartAuthFlow(authRequest.AuthHost, u.ID, accessToken, u.DisplayName)
	if err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	redirectResponse := response{
		Redirect: redirectURL.String(),
	}
	webutils.WriteResponse(w, redirectResponse)
}

// HandleRedirect will handle the redirect from an IndieAuth server to
// continue the auth flow.
func (h *Handler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	if r.URL.Query().Get("error") == "access_denied" {
		// Turned down on the other server, by choice. Back to the stream.
		h.indieAuth.CancelAuthFlow(state)
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}
	code := r.URL.Query().Get("code")
	request, response, err := h.indieAuth.HandleCallbackCode(code, state)
	if err != nil {
		log.Debugln(err)
		msg := `Unable to complete authentication. <a href="/">Go back.</a><hr/>`
		_ = webutils.WriteString(w, msg, http.StatusBadRequest)
		return
	}

	// Check if a user with this auth already exists, if so, log them in.
	if u := h.userRepository.GetUserByAuth(response.Me, models.IndieAuth); u != nil {
		// Handle existing auth.
		log.Debugln("user with provided indieauth already exists, logging them in")

		// Update the current user's access token to point to the existing user id.
		accessToken := request.CurrentAccessToken
		userID := u.ID
		if err := h.userRepository.SetAccessTokenToOwner(accessToken, userID); err != nil {
			webutils.WriteSimpleResponse(w, false, err.Error())
			return
		}

		displayName := utils.MakeSafeStringOfLength(request.DisplayName, config.MaxChatDisplayNameLength)
		authenticatedDisplayName := utils.MakeSafeStringOfLength(u.DisplayName, config.MaxChatDisplayNameLength)
		if displayName != authenticatedDisplayName {
			loginMessage := fmt.Sprintf("**%s** is now authenticated as **%s**", events.EscapeMarkdown(displayName), events.EscapeMarkdown(authenticatedDisplayName))
			if err := h.chat.SendSystemAction(loginMessage, true); err != nil {
				log.Errorln(err)
			}
		}

		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)

		return
	}

	// Otherwise, save this as new auth. The IndieAuth "me" URL is both the auth
	// key and the public profile link, so record it as the profile URL too.
	log.Debug("indieauth token does not already exist, saving it as a new one for the current user")
	if err := h.userRepository.AddAuth(request.UserID, response.Me, models.IndieAuth, &models.LinkedIdentityFields{ProfileURL: response.Me}); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	// Update the current user's authenticated flag so we can show it in
	// the chat UI.
	if err := h.userRepository.SetUserAsAuthenticated(request.UserID); err != nil {
		log.Errorln(err)
	}

	http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
}
