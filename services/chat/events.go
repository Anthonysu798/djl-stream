package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/dispatcher"
	"github.com/Anthonysu798/djl-stream/utils"
)

func (s *Service) userNameChanged(eventData chatClientEvent) {
	var receivedEvent events.NameChangeEvent
	if err := json.Unmarshal(eventData.data, &receivedEvent); err != nil {
		log.Errorln("error unmarshalling to NameChangeEvent", err)
		return
	}

	proposedUsername := receivedEvent.NewName

	// Check if name is on the blocklist
	blocklist := s.configRepository.GetForbiddenUsernameList()

	// Names have a max length
	proposedUsername = utils.MakeSafeStringOfLength(proposedUsername, config.MaxChatDisplayNameLength)

	// Check if the sanitized name is empty or just whitespace
	if strings.TrimSpace(proposedUsername) == "" {
		log.Debugln(logSanitize(eventData.client.User.DisplayName), "attempted to change name to empty or whitespace-only name")
		message := "Display name cannot be empty or contain only whitespace."
		s.sendActionToClient(eventData.client, message)

		// Resend the client's user so their username is in sync.
		eventData.client.sendConnectedClientInfo()

		return
	}

	if blockedName, forbidden := ForbiddenUsername(proposedUsername, blocklist); forbidden {
		// Denied.
		log.Debugln(logSanitize(eventData.client.User.DisplayName), "blocked from changing name to", logSanitize(proposedUsername), "due to blocked name", blockedName)
		message := fmt.Sprintf("You cannot change your name to **%s**.", events.EscapeMarkdown(proposedUsername))
		s.sendActionToClient(eventData.client, message)

		// Resend the client's user so their username is in sync.
		eventData.client.sendConnectedClientInfo()

		return
	}

	// Check if the name is not already assigned to a registered user.
	if available, err := s.userRepository.IsDisplayNameAvailable(proposedUsername); err != nil {
		log.Errorln("error checking if name is available", err)
		return
	} else if !available {
		message := fmt.Sprintf("The name **%s** has already been registered. If this is your name, please authenticate.", events.EscapeMarkdown(proposedUsername))
		s.sendActionToClient(eventData.client, message)

		// Resend the client's user so their username is in sync.
		eventData.client.sendConnectedClientInfo()

		return
	}

	savedUser := s.userRepository.GetUserByToken(eventData.client.accessToken)

	// Guard against nil users
	if savedUser == nil {
		log.Errorln("unable to look up the user that is changing their name")
		return
	}

	// Everybody gets to see a new name, so changing it is a way of writing.
	if s.refusesDuringTimeout(eventData.client, savedUser) {
		return
	}
	oldName := savedUser.DisplayName

	// Check that the new name is different from old.
	if proposedUsername == oldName {
		eventData.client.sendConnectedClientInfo()
		return
	}

	if !savedUser.IsModerator() && s.UsesBlockedWord(proposedUsername) {
		s.sendActionToClient(eventData.client, fmt.Sprintf("You cannot change your name to **%s**.", events.EscapeMarkdown(proposedUsername)))

		// Resend the client's user so their username is in sync.
		eventData.client.sendConnectedClientInfo()
		return
	}

	// Save the new name
	if err := s.userRepository.ChangeUsername(eventData.client.User.ID, proposedUsername); err != nil {
		log.Errorln("error changing username", err)
		s.sendActionToClient(eventData.client, "Your name could not be changed. Please try again.")
		eventData.client.sendConnectedClientInfo()
		return
	}

	// Update the connected clients associated user with the new name
	now := time.Now()
	eventData.client.User = savedUser
	eventData.client.User.NameChangedAt = &now

	// Send chat event letting everyone about about the name change
	savedUser.DisplayName = proposedUsername

	broadcastEvent := events.NameChangeBroadcast{
		Oldname: oldName,
	}
	broadcastEvent.User = savedUser
	broadcastEvent.SetDefaults()
	payload := broadcastEvent.GetBroadcastPayload()
	if err := s.Broadcast(payload); err != nil {
		log.Errorln("error broadcasting NameChangeEvent", err)
		return
	}

	// Send chat user name changed webhook
	receivedEvent.User = savedUser
	receivedEvent.ClientID = eventData.client.Id
	s.webhooks.SendChatEventUsernameChanged(receivedEvent)

	// Resend the client's user so their username is in sync.
	eventData.client.sendConnectedClientInfo()
}

func (s *Service) userColorChanged(eventData chatClientEvent) {
	var receivedEvent events.ColorChangeEvent
	if err := json.Unmarshal(eventData.data, &receivedEvent); err != nil {
		log.Errorln("error unmarshalling to ColorChangeEvent", err)
		return
	}

	// Verify this color is valid
	if receivedEvent.NewColor > config.MaxUserColor {
		log.Errorln("invalid color requested when changing user display color")
		return
	}

	// Save the new color
	if err := s.userRepository.ChangeUserColor(eventData.client.User.ID, receivedEvent.NewColor); err != nil {
		log.Errorln("error changing user display color", err)
	}

	// Resend client's user info with new color, otherwise the name change dialog would still show the old color
	eventData.client.User.DisplayColor = receivedEvent.NewColor
	eventData.client.sendConnectedClientInfo()
}

func (s *Service) userMessageSent(eventData chatClientEvent) {
	var event events.UserMessageEvent
	if err := json.Unmarshal(eventData.data, &event); err != nil {
		log.Errorln("error unmarshalling to UserMessageEvent", err)
		return
	}

	event.SetDefaults()
	event.ClientID = eventData.client.Id

	// Ignore empty messages
	if event.Empty() {
		return
	}

	// Ignore if the stream has been offline
	if !s.getStatus().Online && s.getStatus().LastDisconnectTime != nil {
		disconnectedTime := s.getStatus().LastDisconnectTime.Time
		if time.Since(disconnectedTime) > 5*time.Minute {
			return
		}
	}

	event.User = s.userRepository.GetUserByToken(eventData.client.accessToken)

	// Guard against nil users
	if event.User == nil {
		return
	}

	// This user was just read from the database, so a timeout holds in every tab
	// and after a restart.
	if s.refusesDuringTimeout(eventData.client, event.User) {
		return
	}

	// Run inbound-message filters (plugin filterChatMessage handlers) before
	// broadcast. A filter may rewrite event.Body in place or drop the message.
	if s.events != nil && !s.events.ApplyFilters(context.Background(), dispatcher.Event{Type: models.MessageSent, Payload: &event}) {
		return
	}

	payload := event.GetBroadcastPayload()
	if err := s.Broadcast(payload); err != nil {
		log.Errorln("error broadcasting UserMessageEvent payload", err)
		return
	}

	// Send chat message sent webhook
	s.webhooks.SendChatEvent(&event)
	s.chatMessagesSentCounter.Inc()
	s.chatMessageRepository.SaveUserMessage(event)
	eventData.client.MessageCount++
}

// refusesDuringTimeout tells a user who is timed out how long it still takes,
// and reports whether they are.
func (s *Service) refusesDuringTimeout(client *Client, user *models.User) bool {
	until := user.ActiveTimeout()
	if until == nil {
		return false
	}

	left := "less than a minute"
	if minutes := int(math.Ceil(time.Until(*until).Minutes())); minutes > 1 {
		left = fmt.Sprintf("%d minutes", minutes)
	}
	s.sendActionToClient(client, fmt.Sprintf("You are timed out. You can write again in %s.", left))

	// The client may have missed the start of it.
	client.User = user
	client.sendConnectedClientInfo()
	return true
}

func logSanitize(userValue string) string {
	// strip carriage return and newline from user-submitted values to prevent log injection
	sanitizedValue := strings.ReplaceAll(userValue, "\n", "")
	sanitizedValue = strings.ReplaceAll(sanitizedValue, "\r", "")

	return fmt.Sprintf("userSuppliedValue(%s)", sanitizedValue)
}
