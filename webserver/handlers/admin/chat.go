package admin

// this is endpoint logic

import (
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// ExternalUpdateMessageVisibility updates an array of message IDs to have the same visiblity.
func (a *Admin) ExternalUpdateMessageVisibility(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	a.UpdateMessageVisibility(w, r)
}

// UpdateMessageVisibility updates an array of message IDs to have the same visiblity.
func (a *Admin) UpdateMessageVisibility(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// nolint:goconst
		webutils.WriteSimpleResponse(w, false, r.Method+" not supported")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var request generated.MessageVisibilityUpdate

	if err := decoder.Decode(&request); err != nil {
		log.Errorln(err)
		webutils.WriteSimpleResponse(w, false, "")
		return
	}

	if request.IdArray == nil || request.Visible == nil {
		webutils.WriteSimpleResponse(w, false, "missing required fields: idArray and visible are required")
		return
	}

	// The admin is in charge of every chat. Moderators are those of the server's
	// own, and channels have others.
	change := a.chat.SetMessagesVisibility
	moderator := middleware.UserFromRequest(r)
	if moderator != nil {
		change = a.chat.SetOwnMessagesVisibility
	}
	if err := change(*request.IdArray, *request.Visible, moderator); errors.Is(err, chat.ErrNotOwnMessages) {
		webutils.WriteSimpleResponse(w, false, "only the admin can do this")
		return
	} else if err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	webutils.WriteSimpleResponse(w, true, "changed")
}

// BanIPAddress will manually ban an IP address.
func (a *Admin) BanIPAddress(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	configValue, success := getValueFromRequest(w, r)
	if !success {
		webutils.WriteSimpleResponse(w, false, "unable to ban IP address")
		return
	}

	ipAddress, ok := configValue.Value.(string)
	if !ok || net.ParseIP(ipAddress) == nil {
		webutils.WriteSimpleResponse(w, false, "invalid IP address")
		return
	}

	if err := a.authRepository.BanIPAddress(ipAddress, "manually added"); err != nil {
		webutils.WriteSimpleResponse(w, false, "error saving IP address ban")
		return
	}

	webutils.WriteSimpleResponse(w, true, "IP address banned")
}

// UnBanIPAddress will remove an IP address ban.
func (a *Admin) UnBanIPAddress(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	configValue, success := getValueFromRequest(w, r)
	if !success {
		webutils.WriteSimpleResponse(w, false, "unable to unban IP address")
		return
	}

	ipAddress, ok := configValue.Value.(string)
	if !ok {
		webutils.WriteSimpleResponse(w, false, "invalid IP address")
		return
	}

	if err := a.authRepository.RemoveIPAddressBan(ipAddress); err != nil {
		webutils.WriteSimpleResponse(w, false, "error removing IP address ban")
		return
	}

	webutils.WriteSimpleResponse(w, true, "IP address unbanned")
}

// GetIPAddressBans will return all the banned IP addresses.
func (a *Admin) GetIPAddressBans(w http.ResponseWriter, r *http.Request) {
	bans, err := a.authRepository.GetIPAddressBans()
	if err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	webutils.WriteResponse(w, bans)
}

// UpdateUserEnabled enable or disable a single user by ID.
func (a *Admin) UpdateUserEnabled(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webutils.WriteSimpleResponse(w, false, r.Method+" not supported")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var request generated.UpdateUserEnabledJSONBody

	if err := decoder.Decode(&request); err != nil {
		log.Errorln(err)
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	if request.UserId == nil || *request.UserId == "" || request.Enabled == nil {
		webutils.WriteSimpleResponse(w, false, "must provide userId and enabled state")
		return
	}

	user := a.userRepository.GetUserByID(*request.UserId)
	if user == nil {
		webutils.WriteSimpleResponse(w, false, "user not found")
		return
	}

	// Moderators can block visitors. Lifting a ban, which may be the admin's, is
	// up to the admin.
	moderator := middleware.UserFromRequest(r)
	if moderator != nil && (*request.Enabled || !a.mayModeratorsBlock(user)) {
		webutils.WriteSimpleResponse(w, false, "only the admin can do this")
		return
	}

	// Their messages would be back while they are kept out.
	if *request.Enabled && a.isSuspended(user.ID) {
		webutils.WriteSimpleResponseWithCode(w, false, "The account of this person is suspended. Restore it on the Accounts page.", errorCodeHasAccount)
		return
	}

	if err := a.updateUserStatus(request, moderator); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	if !*request.Enabled {
		a.handleUserDisabling(user, moderator)
	}

	webutils.WriteSimpleResponse(w, true, fmt.Sprintf("%s enabled: %t", *request.UserId, *request.Enabled))
}

func (a *Admin) isSuspended(userID string) bool {
	account, err := a.accounts.AccountByUserID(userID)
	return err == nil && account.SuspendedAt != nil
}

// mayModeratorsBlock reports whether blocking somebody is not only up to the
// admin, as it is with other moderators and with people who have an account.
// Blocking those would silence them in every channel, also in their own.
func (a *Admin) mayModeratorsBlock(user *models.User) bool {
	if user.IsModerator() {
		return false
	}
	_, err := a.accounts.AccountByUserID(user.ID)
	if err != nil && !errors.Is(err, models.ErrAccountNotFound) {
		log.Errorln("unable to look up the account of a chat user:", err)
	}
	return errors.Is(err, models.ErrAccountNotFound)
}

// UpdateUserTimeout keeps a user from writing in chat for some minutes, or lets
// them write again.
func (a *Admin) UpdateUserTimeout(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	var request generated.UserTimeoutUpdate
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		webutils.WriteSimpleResponse(w, false, "unable to read the timeout")
		return
	}
	if request.UserId == nil || request.Minutes == nil || !request.Minutes.Valid() {
		webutils.WriteSimpleResponse(w, false, "must provide userId and minutes: 1, 10 or 60, or 0 to end the timeout")
		return
	}

	user := a.userRepository.GetUserByID(*request.UserId)
	if user == nil {
		webutils.WriteSimpleResponse(w, false, "user not found")
		return
	}
	if user.IsBot {
		webutils.WriteSimpleResponse(w, false, "bots cannot be timed out")
		return
	}
	// As with bans, what happens to moderators is up to the admin. A timeout of
	// a visitor is short, so any moderator can end it.
	if middleware.UserFromRequest(r) != nil && user.IsModerator() {
		webutils.WriteSimpleResponse(w, false, "only the admin can do this")
		return
	}

	var until *time.Time
	message := "timeout ended"
	if *request.Minutes > 0 {
		end := time.Now().Add(time.Duration(*request.Minutes) * time.Minute)
		until = &end
		message = "timeout set"
	}
	if err := a.userRepository.SetTimeout(user.ID, until); err != nil {
		log.Errorln("error changing user timeout", err)
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	// Tell every place where the user has chat open.
	if err := a.chat.SendConnectedClientInfoToUser(user.ID); err != nil {
		log.Debugln(err)
	}

	webutils.WriteSimpleResponse(w, true, message)
}

func (a *Admin) updateUserStatus(request generated.UpdateUserEnabledJSONBody, moderator *models.User) error {
	if err := a.userRepository.SetEnabled(*request.UserId, *request.Enabled, ""); err != nil {
		log.Errorln("error changing user enabled status", err)
		return err
	}

	if moderator != nil {
		return a.hideOwnMessages(*request.UserId, moderator)
	}

	messageIDs, err := a.chatMessageRepository.GetMessageIdsForUserID(*request.UserId)
	if err != nil {
		return errors.Wrap(err, "error fetching user messages")
	}

	if !*request.Enabled && len(messageIDs) > 0 {
		if err := a.chat.SetMessagesVisibility(messageIDs, *request.Enabled, nil); err != nil {
			log.Errorln("error changing user messages visibility", err)
			return err
		}
	}
	return nil
}

// hideOwnMessages hides what a user wrote in the server's own chat, which is as
// far as its moderators can go.
func (a *Admin) hideOwnMessages(userID string, moderator *models.User) error {
	messages, err := a.chatMessageRepository.GetMessagesFromUser(userID)
	if err != nil {
		return errors.Wrap(err, "error fetching user messages")
	}
	if len(messages) == 0 {
		return nil
	}

	messageIDs := make([]string, len(messages))
	for i, message := range messages {
		messageIDs[i] = message.ID
	}
	if err := a.chat.SetOwnMessagesVisibility(messageIDs, false, moderator); err != nil {
		log.Errorln("error changing user messages visibility", err)
		return err
	}
	return nil
}

// handleUserDisabling disconnects a user who was blocked and bans the addresses
// they came from. When a moderator did it, that is about the server's own chat
// only.
func (a *Admin) handleUserDisabling(disabledUser, moderator *models.User) {
	clients := a.chat.OwnClientsForUser(disabledUser.ID)
	if moderator == nil {
		clients, _ = a.chat.GetClientsForUser(disabledUser.ID)
	}
	if len(clients) == 0 {
		return
	}

	a.chat.DisconnectClients(clients)
	// Only where they were: the people in the server's own chat may never have
	// seen somebody from a channel.
	if slices.ContainsFunc(clients, func(client *chat.Client) bool { return client.ChannelID() == models.MainChannelID }) {
		displayName := utils.MakeSafeStringOfLength(disabledUser.DisplayName, config.MaxChatDisplayNameLength)
		_ = a.chat.SendSystemAction(fmt.Sprintf("**%s** has been removed from chat.", events.EscapeMarkdown(displayName)), true)
	}

	localIP4Address := "127.0.0.1"
	localIP6Address := "::1"

	for _, client := range clients {
		ipAddress := client.IPAddress
		if ipAddress != localIP4Address && ipAddress != localIP6Address {
			reason := fmt.Sprintf("Banning of %s", disabledUser.DisplayName)
			ban := a.authRepository.BanIPAddress
			if moderator != nil {
				reason += " from the server's own chat, by a moderator"
				ban = a.authRepository.BanIPAddressFromOwnChat
			}
			if err := ban(ipAddress, reason); err != nil {
				log.Errorln("error banning IP address: ", err)
			}
		}
	}
}

// GetDisabledUsers will return all the disabled users.
func (a *Admin) GetDisabledUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	users := a.withModerationDetails(a.userRepository.GetDisabledUsers())
	webutils.WriteResponse(w, users)
}

// UpdateUserModerator will set the moderator status for a user ID.
func (a *Admin) UpdateUserModerator(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webutils.WriteSimpleResponse(w, false, r.Method+" not supported")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var req generated.UpdateUserModeratorJSONBody

	if err := decoder.Decode(&req); err != nil {
		webutils.WriteSimpleResponse(w, false, "")
		return
	}

	if req.UserId == nil || req.IsModerator == nil {
		webutils.WriteSimpleResponse(w, false, "must provide userId and isModerator")
		return
	}
	if a.userRepository.GetUserByID(*req.UserId) == nil {
		webutils.WriteSimpleResponse(w, false, "user not found")
		return
	}

	// Update the user object with new moderation access.
	if err := a.userRepository.SetModerator(*req.UserId, *req.IsModerator); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	// Update the clients for this user to know about the moderator access change.
	if err := a.chat.SendConnectedClientInfoToUser(*req.UserId); err != nil {
		log.Debugln(err)
	}

	webutils.WriteSimpleResponse(w, true, fmt.Sprintf("%s is moderator: %t", *req.UserId, *req.IsModerator))
}

// GetModerators will return a list of moderator users.
func (a *Admin) GetModerators(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	users := a.withModerationDetails(a.userRepository.GetModeratorUsers())
	webutils.WriteResponse(w, users)
}

// GetChatMessages returns all of the chat messages, unfiltered.
func (a *Admin) GetChatMessages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	messages := a.chatMessageRepository.GetChatModerationHistory()
	webutils.WriteResponse(w, a.withAuthors(messages))
}

// withAuthors adds to messages what only the admin gets to see of their author:
// the account, and until when they are timed out.
func (a *Admin) withAuthors(messages []interface{}) []interface{} {
	type moderatedMessage struct {
		events.UserMessageEvent
		User *models.UserWithDisabledReason `json:"user"`
	}

	timeouts, err := a.userRepository.GetRunningTimeouts()
	if err != nil {
		log.Errorln(err)
	}
	authors := map[string]*models.User{}
	for _, message := range messages {
		if event, ok := message.(events.UserMessageEvent); ok && event.User != nil {
			authors[event.User.ID] = event.User
		}
	}
	accounts := a.accountsOf(slices.Collect(maps.Values(authors)))
	if len(timeouts) == 0 && len(accounts) == 0 {
		return messages
	}

	// The messages belong to the repository's cache.
	result := slices.Clone(messages)
	for i, message := range result {
		event, ok := message.(events.UserMessageEvent)
		if !ok || event.User == nil {
			continue
		}
		until, isTimedOut := timeouts[event.User.ID]
		account, hasAccount := accounts[event.User.ID]
		if !isTimedOut && !hasAccount {
			continue
		}
		author := &models.UserWithDisabledReason{User: event.User}
		if isTimedOut {
			author.TimeoutUntil = &until
		}
		if hasAccount {
			author.Account = &account
		}
		result[i] = moderatedMessage{UserMessageEvent: event, User: author}
	}
	return result
}

// SendSystemMessage will send an official "SYSTEM" message to chat on behalf of your server.
func (a *Admin) SendSystemMessage(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var message events.SystemMessageEvent
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		webutils.InternalErrorHandler(w, err)
		return
	}

	if err := a.chat.SendSystemMessage(message.Body, false); err != nil {
		webutils.BadRequestHandler(w, err)
	}

	webutils.WriteSimpleResponse(w, true, "sent")
}

// SendSystemMessageToConnectedClient will handle incoming requests to send a single message to a single connected client by ID.
func (a *Admin) SendSystemMessageToConnectedClient(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	clientIDText, err := utils.GetURLParam(r, "clientId")
	if err != nil {
		webutils.BadRequestHandler(w, err)
		return
	}

	clientIDNumeric, err := strconv.ParseUint(clientIDText, 10, 32)
	if err != nil {
		webutils.BadRequestHandler(w, err)
		return
	}

	// var message events.SystemMessageEvent
	var message generated.SendSystemMessageJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		webutils.InternalErrorHandler(w, err)
		return
	}

	if message.Body == nil {
		webutils.WriteSimpleResponse(w, false, "no message body provided")
		return
	}

	a.chat.SendSystemMessageToClient(uint(clientIDNumeric), *message.Body)
	webutils.WriteSimpleResponse(w, true, "sent")
}

// SendUserMessage will send a message to chat on behalf of a user. *Depreciated*.
func (a *Admin) SendUserMessage(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	webutils.BadRequestHandler(w, errors.New("no longer supported. see /api/integrations/chat/send"))
}

// SendIntegrationChatMessage will send a chat message on behalf of an external chat integration.
func (a *Admin) SendIntegrationChatMessage(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	name := integration.DisplayName

	if name == "" {
		webutils.BadRequestHandler(w, errors.New("unknown integration for provided access token"))
		return
	}

	var event events.UserMessageEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		webutils.InternalErrorHandler(w, err)
		return
	}
	event.SetDefaults()
	event.RenderBody()
	event.Type = "CHAT"

	if event.Empty() {
		webutils.BadRequestHandler(w, errors.New("invalid message"))
		return
	}

	event.User = &models.User{
		ID:           integration.ID,
		DisplayName:  name,
		DisplayColor: integration.DisplayColor,
		CreatedAt:    integration.CreatedAt,
		IsBot:        true,
	}

	if err := a.chat.BroadcastEvent(&event); err != nil {
		webutils.BadRequestHandler(w, err)
		return
	}

	a.chatMessageRepository.SaveUserMessage(event)

	webutils.WriteSimpleResponse(w, true, "sent")
}

// SendChatAction will send a generic chat action.
func (a *Admin) SendChatAction(integration models.ExternalAPIUser, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var message events.SystemActionEvent
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		webutils.InternalErrorHandler(w, err)
		return
	}

	if err := a.chat.SendSystemAction(message.Body, false); err != nil {
		webutils.BadRequestHandler(w, err)
		return
	}

	webutils.WriteSimpleResponse(w, true, "sent")
}

// SetEnableEstablishedChatUserMode sets the requirement for a chat user
// to be "established" for some time before taking part in chat.
func (a *Admin) SetEnableEstablishedChatUserMode(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	configValue, success := getValueFromRequest(w, r)
	if !success {
		webutils.WriteSimpleResponse(w, false, "unable to update chat established user only mode")
		return
	}

	value, ok := valueOf[bool](w, configValue)
	if !ok {
		return
	}
	if err := a.configRepository.SetChatEstablishedUsersOnlyMode(value); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	webutils.WriteSimpleResponse(w, true, "chat established users only mode updated")
}
