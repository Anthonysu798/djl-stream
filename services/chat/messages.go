package chat

import (
	"errors"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
)

// ErrNotOwnMessages is why somebody who moderates the server's own chat can't
// change messages of a channel.
var ErrNotOwnMessages = errors.New("these are messages of a channel, not of this server's own chat")

// SetMessagesVisibility sets the visibility of multiple messages by ID, in
// whichever chats they are. Each chat only hears about its own.
func (s *Service) SetMessagesVisibility(messageIDs []string, visibility bool, moderator *models.User) error {
	own, elsewhere, err := s.sortByChannel(messageIDs)
	if err != nil {
		return err
	}

	if len(own) > 0 || len(elsewhere) == 0 {
		err = s.setOwnMessagesVisibility(own, visibility, moderator)
	}
	for channelID, ids := range elsewhere {
		err = errors.Join(err, s.HideChannelMessages(channelID, ids, visibility))
	}
	return err
}

// HideFromScreens takes messages away from everybody who is looking at them. They
// are not marked as hidden, for somebody whose messages may come back.
func (s *Service) HideFromScreens(messageIDs []string) error {
	own, elsewhere, err := s.sortByChannel(messageIDs)
	if err != nil {
		return err
	}
	hide := func(channelID string, ids []string) events.EventPayload {
		event := events.SetMessageVisibilityEvent{MessageIDs: ids}
		event.Event.SetDefaults()
		event.ChannelID = channelID
		return event.GetBroadcastPayload()
	}
	if len(own) > 0 {
		err = s.Broadcast(hide(models.MainChannelID, own))
	}
	for channelID, ids := range elsewhere {
		err = errors.Join(err, s.sendToChannel(channelID, hide(channelID, ids)))
	}
	return err
}

// SetOwnMessagesVisibility is SetMessagesVisibility for somebody who only
// moderates the server's own chat. It changes nothing when one of the messages
// belongs to a channel.
func (s *Service) SetOwnMessagesVisibility(messageIDs []string, visibility bool, moderator *models.User) error {
	_, elsewhere, err := s.sortByChannel(messageIDs)
	if err != nil {
		return err
	}
	if len(elsewhere) > 0 {
		return ErrNotOwnMessages
	}
	return s.setOwnMessagesVisibility(messageIDs, visibility, moderator)
}

// sortByChannel separates messages of the server's own chat from those of
// channels. Messages that are gone count as its own: they may still be on the
// screens of the people there.
func (s *Service) sortByChannel(messageIDs []string) (own []string, elsewhere map[string][]string, err error) {
	channels, err := s.chatMessageRepository.GetChannelsOfMessages(messageIDs)
	if err != nil {
		log.Errorln(err)
		return nil, nil, err
	}
	if len(channels) == 0 {
		return messageIDs, nil, nil
	}

	elsewhere = map[string][]string{}
	for _, id := range messageIDs {
		if channelID, ok := channels[id]; ok {
			elsewhere[channelID] = append(elsewhere[channelID], id)
		} else {
			own = append(own, id)
		}
	}
	return own, elsewhere, nil
}

func (s *Service) setOwnMessagesVisibility(messageIDs []string, visibility bool, moderator *models.User) error {
	// Save new message visibility
	if err := s.chatMessageRepository.SetMessageVisibilityForMessageIDs(messageIDs, visibility); err != nil {
		log.Errorln(err)
		return err
	}

	// Send an event letting the chat clients know to hide or show
	// the messages.
	event := events.SetMessageVisibilityEvent{
		MessageIDs: messageIDs,
		Visible:    visibility,
	}
	event.User = moderator
	event.Event.SetDefaults()

	payload := event.GetBroadcastPayload()
	if err := s.Broadcast(payload); err != nil {
		return errors.New("error broadcasting message visibility payload " + err.Error())
	}

	s.webhooks.SendChatEventSetMessageVisibility(event)

	return nil
}
