package chatmessagerepository

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/datastore"

	log "github.com/sirupsen/logrus"
)

const maxBacklogNumber = 50 // Return max number of messages in history request

// ChatMessageRepository stores the messages of every chat. What doesn't say
// otherwise is about the server's own chat, models.MainChannelID.
type ChatMessageRepository interface {
	// SaveUserMessage saves a message in the channel that the event names.
	SaveUserMessage(event events.UserMessageEvent)
	SaveFederatedAction(event events.FediverseEngagementEvent)
	SaveEvent(id string, userID *string, body string, eventType string, hidden *time.Time, timestamp time.Time, image *string, link *string, title *string, subtitle *string)
	GetChatModerationHistory() []interface{}
	GetChatHistory() []interface{}
	GetMessagesFromUser(userID string) ([]events.UserMessageEvent, error)
	// GetMessageIdsForUserID has the messages of a user in every channel.
	GetMessageIdsForUserID(userID string) ([]string, error)
	// SetMessageVisibilityForMessageIDs changes messages of any channel.
	SetMessageVisibilityForMessageIDs(messageIDs []string, visible bool) error
	GetMessagesCount() int64

	// GetChannelHistory returns the latest visible messages of a channel, the
	// oldest first.
	GetChannelHistory(channelID string) ([]events.UserMessageEvent, error)
	// SetChannelMessageVisibility leaves out what does not belong to the channel,
	// and returns the messages that do.
	SetChannelMessageVisibility(channelID string, messageIDs []string, visible bool) ([]string, error)
	// GetChannelsOfMessages maps messages to their channel. Those of the server's
	// own chat, and those that are gone, are not in it.
	GetChannelsOfMessages(messageIDs []string) (map[string]string, error)
	// GetWrittenBy returns what a user wrote in any chat and is still stored, the
	// oldest first.
	GetWrittenBy(userID string) ([]WrittenMessage, error)
}

// WrittenMessage is a message as its author gets a copy of it.
type WrittenMessage struct {
	// Channel is the address of the channel, or empty when it is gone.
	Channel   string
	Body      string
	Timestamp time.Time
	Hidden    bool
}

type SqlChatMessageRepository struct {
	datastore    *datastore.Datastore
	historyCache historyCache
}

// historyCache keeps the moderation history of the server's own chat.
type historyCache struct {
	mu       sync.Mutex
	messages []interface{}
	// changes counts how often there was something new, so that what was read
	// before that is not kept.
	changes int
}

func (c *historyCache) get() (messages []interface{}, changes int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.messages, c.changes
}

func (c *historyCache) keep(messages []interface{}, changes int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.changes == changes {
		c.messages = messages
	}
}

func (c *historyCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = nil
	c.changes++
}

// New will create a new instance of the ChatMessageRepository.
func New(datastore *datastore.Datastore) ChatMessageRepository {
	r := SqlChatMessageRepository{
		datastore: datastore,
	}

	return &r
}

// SaveUserMessage will save a single chat event to the messages database.
func (r *SqlChatMessageRepository) SaveUserMessage(event events.UserMessageEvent) {
	r.save(db.InsertChatMessageParams{
		ID:        event.ID,
		UserID:    nullString(&event.User.ID),
		Body:      nullString(&event.Body),
		EventType: nullString(&event.Type),
		HiddenAt:  nullTime(event.HiddenAt),
		Timestamp: nullTime(&event.Timestamp),
		ChannelID: event.ChannelID,
	})
}

func (r *SqlChatMessageRepository) SaveFederatedAction(event events.FediverseEngagementEvent) {
	r.SaveEvent(event.ID, nil, event.Body, event.Type, nil, event.Timestamp, event.Image, &event.Link, &event.UserAccountName, nil)
}

// nolint: unparam
func (r *SqlChatMessageRepository) SaveEvent(id string, userID *string, body string, eventType string, hidden *time.Time, timestamp time.Time, image *string, link *string, title *string, subtitle *string) {
	r.save(db.InsertChatMessageParams{
		ID:        id,
		UserID:    nullString(userID),
		Body:      nullString(&body),
		EventType: nullString(&eventType),
		HiddenAt:  nullTime(hidden),
		Timestamp: nullTime(&timestamp),
		Image:     nullString(image),
		Link:      nullString(link),
		Title:     nullString(title),
		Subtitle:  nullString(subtitle),
		ChannelID: models.MainChannelID,
	})
}

func (r *SqlChatMessageRepository) save(message db.InsertChatMessageParams) {
	if message.ChannelID == models.MainChannelID {
		defer r.historyCache.clear()
	}

	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	if err := r.datastore.GetQueries().InsertChatMessage(context.Background(), message); err != nil {
		log.Errorln("error saving", message.EventType.String, err)
	}
}

func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func nullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *value, Valid: true}
}

func makeUserMessageEventFromRowData(row rowData) events.UserMessageEvent {
	scopes := ""
	if row.userScopes != nil {
		scopes = *row.userScopes
	}

	previousUsernames := []string{}
	if row.previousUsernames != nil {
		previousUsernames = strings.Split(*row.previousUsernames, ",")
	}

	displayName := ""
	if row.userDisplayName != nil {
		displayName = *row.userDisplayName
	}

	displayColor := 0
	if row.userDisplayColor != nil {
		displayColor = *row.userDisplayColor
	}

	createdAt := time.Time{}
	if row.userCreatedAt != nil {
		createdAt = *row.userCreatedAt
	}

	isBot := (row.userType != nil && *row.userType == "API")
	scopeSlice := strings.Split(scopes, ",")

	u := models.User{
		ID:              *row.userID,
		DisplayName:     displayName,
		DisplayColor:    displayColor,
		CreatedAt:       createdAt,
		DisabledAt:      row.userDisabledAt,
		NameChangedAt:   row.userNameChangedAt,
		PreviousNames:   previousUsernames,
		AuthenticatedAt: row.userAuthenticatedAt,
		Authenticated:   row.userAuthenticatedAt != nil,
		Scopes:          scopeSlice,
		IsBot:           isBot,
	}

	message := events.UserMessageEvent{
		Event: events.Event{
			Type:      row.eventType,
			ID:        row.id,
			Timestamp: row.timestamp,
		},
		UserEvent: events.UserEvent{
			User:     &u,
			HiddenAt: row.hiddenAt,
		},
		MessageEvent: events.MessageEvent{
			Body:    row.body,
			RawBody: row.body,
		},
	}

	return message
}

func makeSystemMessageChatEventFromRowData(row rowData) events.SystemMessageEvent {
	message := events.SystemMessageEvent{
		Event: events.Event{
			Type:      row.eventType,
			ID:        row.id,
			Timestamp: row.timestamp,
		},
		MessageEvent: events.MessageEvent{
			Body:    row.body,
			RawBody: row.body,
		},
	}
	return message
}

func makeActionMessageChatEventFromRowData(row rowData) events.ActionEvent {
	message := events.ActionEvent{
		Event: events.Event{
			Type:      row.eventType,
			ID:        row.id,
			Timestamp: row.timestamp,
		},
		MessageEvent: events.MessageEvent{
			Body:    row.body,
			RawBody: row.body,
		},
	}
	return message
}

func makeFederatedActionChatEventFromRowData(row rowData) events.FediverseEngagementEvent {
	message := events.FediverseEngagementEvent{
		Event: events.Event{
			Type:      row.eventType,
			ID:        row.id,
			Timestamp: row.timestamp,
		},
		MessageEvent: events.MessageEvent{
			Body:    row.body,
			RawBody: row.body,
		},
		Image:           row.image,
		Link:            *row.link,
		UserAccountName: *row.title,
	}
	return message
}

type rowData struct {
	timestamp         time.Time
	image             *string
	previousUsernames *string

	userDisplayName  *string
	userDisplayColor *int
	userID           *string
	title            *string
	subtitle         *string
	link             *string

	userType            *string
	userScopes          *string
	hiddenAt            *time.Time
	userCreatedAt       *time.Time
	userDisabledAt      *time.Time
	userAuthenticatedAt *time.Time
	userNameChangedAt   *time.Time
	body                string
	eventType           models.EventType
	id                  string
}

func getChat(rows *sql.Rows) ([]interface{}, error) {
	history := make([]interface{}, 0)

	for rows.Next() {
		row := rowData{}

		// Convert a database row into a chat event
		if err := rows.Scan(
			&row.id,
			&row.userID,
			&row.body,
			&row.title,
			&row.subtitle,
			&row.image,
			&row.link,
			&row.eventType,
			&row.hiddenAt,
			&row.timestamp,
			&row.userDisplayName,
			&row.userDisplayColor,
			&row.userCreatedAt,
			&row.userDisabledAt,
			&row.previousUsernames,
			&row.userNameChangedAt,
			&row.userAuthenticatedAt,
			&row.userScopes,
			&row.userType,
		); err != nil {
			return nil, err
		}

		var message interface{}

		switch row.eventType {
		case events.MessageSent:
			message = makeUserMessageEventFromRowData(row)
		case events.SystemMessageSent:
			message = makeSystemMessageChatEventFromRowData(row)
		case events.ChatActionSent:
			message = makeActionMessageChatEventFromRowData(row)
		case events.FediverseEngagementFollow:
			message = makeFederatedActionChatEventFromRowData(row)
		case events.FediverseEngagementLike:
			message = makeFederatedActionChatEventFromRowData(row)
		case events.FediverseEngagementRepost:
			message = makeFederatedActionChatEventFromRowData(row)
		}

		history = append(history, message)
	}

	return history, nil
}

// GetChatModerationHistory will return all the chat messages suitable for moderation purposes.
func (r *SqlChatMessageRepository) GetChatModerationHistory() []interface{} {
	cached, changes := r.historyCache.get()
	if cached != nil {
		return cached
	}

	tx, err := r.datastore.DB.Begin()
	if err != nil {
		log.Errorln("error fetching chat moderation history", err)
		return nil
	}

	defer tx.Rollback() // nolint

	// Get all messages regardless of visibility
	query := "SELECT messages.id, user_id, body, title, subtitle, image, link, eventType, hidden_at, timestamp, display_name, display_color, created_at, disabled_at, previous_names, namechanged_at, authenticated_at, scopes, type FROM messages INNER JOIN users ON messages.user_id = users.id WHERE channel_id = '' ORDER BY timestamp DESC"
	stmt, err := tx.Prepare(query)
	if err != nil {
		log.Errorln("error fetching chat moderation history", err)
		return nil
	}

	rows, err := stmt.Query()
	if err != nil {
		log.Errorln("error fetching chat moderation history", err)
		return nil
	}

	defer stmt.Close()
	defer rows.Close()

	result, err := getChat(rows)
	if err != nil {
		log.Errorln(err)
		log.Errorln("There is a problem enumerating chat message rows. Please report this:", query)
		return nil
	}

	r.historyCache.keep(result, changes)

	if err = tx.Commit(); err != nil {
		log.Errorln("error fetching chat moderation history", err)
		return nil
	}

	return result
}

// GetChatHistory will return all the chat messages suitable for returning as user-facing chat history.
func (r *SqlChatMessageRepository) GetChatHistory() []interface{} {
	tx, err := r.datastore.DB.Begin()
	if err != nil {
		log.Errorln("error fetching chat history", err)
		return nil
	}

	defer tx.Rollback() // nolint

	// Get all visible messages
	query := "SELECT messages.id, messages.user_id, messages.body, messages.title, messages.subtitle, messages.image, messages.link, messages.eventType, messages.hidden_at, messages.timestamp, users.display_name, users.display_color, users.created_at, users.disabled_at, users.previous_names, users.namechanged_at, users.authenticated_at, users.scopes, users.type FROM users JOIN messages ON users.id = messages.user_id WHERE messages.channel_id = '' AND hidden_at IS NULL AND disabled_at IS NULL ORDER BY timestamp DESC LIMIT ?"

	stmt, err := tx.Prepare(query)
	if err != nil {
		log.Errorln("error fetching chat history", err)
		return nil
	}

	rows, err := stmt.Query(maxBacklogNumber)
	if err != nil {
		log.Errorln("error fetching chat history", err)
		return nil
	}

	defer stmt.Close()
	defer rows.Close()

	m, err := getChat(rows)
	if err != nil {
		log.Errorln(err)
		log.Errorln("There is a problem enumerating chat message rows. Please report this:", query)
		return nil
	}

	if err = tx.Commit(); err != nil {
		log.Errorln("error fetching chat history", err)
		return nil
	}

	// Invert order of messages
	for i, j := 0, len(m)-1; i < j; i, j = i+1, j-1 {
		m[i], m[j] = m[j], m[i]
	}

	return m
}

// GetMessagesFromUser returns what a user wrote in the server's own chat.
func (r *SqlChatMessageRepository) GetMessagesFromUser(userID string) ([]events.UserMessageEvent, error) {
	query, err := r.datastore.GetQueries().GetMessagesFromUser(context.Background(), sql.NullString{String: userID, Valid: true})
	if err != nil {
		return nil, err
	}

	results := make([]events.UserMessageEvent, len(query))
	for i, row := range query {
		results[i] = events.UserMessageEvent{
			Event: events.Event{
				Timestamp: row.Timestamp.Time,
				ID:        row.ID,
			},
			MessageEvent: events.MessageEvent{
				Body: row.Body.String,
			},
		}
	}

	return results, nil
}

// GetMessageIdsForUserID will return the chat message IDs for a specific user,
// in every channel.
func (r *SqlChatMessageRepository) GetMessageIdsForUserID(userID string) ([]string, error) {
	defer r.historyCache.clear()

	tx, err := r.datastore.DB.Begin()
	if err != nil {
		return nil, errors.New("error while setting message visibility")
	}

	defer tx.Rollback() // nolint
	query := "SELECT messages.id, user_id, body, title, subtitle, image, link, eventType, hidden_at, timestamp, display_name, display_color, created_at, disabled_at,  previous_names, namechanged_at, authenticated_at, scopes, type FROM messages INNER JOIN users ON messages.user_id = users.id WHERE user_id IS ?"

	stmt, err := tx.Prepare(query)
	if err != nil {
		return nil, errors.New("error while setting message visibility")
	}

	rows, err := stmt.Query(userID)
	if err != nil {
		log.Errorln("error while setting message visibility", err)
		return nil, errors.New("error while setting message visibility")
	}

	defer stmt.Close()
	defer rows.Close()

	// Get a list of IDs to send to the connected clients to hide
	ids := make([]string, 0)

	messages, err := getChat(rows)
	if err != nil {
		log.Errorln(err)
		return nil, errors.New("There is a problem enumerating chat message rows. Please report this: " + query)
	}

	if len(messages) == 0 {
		return []string{}, nil
	}

	for _, message := range messages {
		ids = append(ids, message.(events.UserMessageEvent).ID)
	}

	if err = tx.Commit(); err != nil {
		return nil, errors.New("error while setting message visibility")
	}

	// Tell the clients to hide/show these messages.
	return ids, nil
}

func (r *SqlChatMessageRepository) SetMessageVisibilityForMessageIDs(messageIDs []string, visible bool) error {
	defer r.historyCache.clear()

	if len(messageIDs) == 0 {
		return nil
	}

	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()

	tx, err := r.datastore.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	// nolint:gosec
	stmt, err := tx.Prepare("UPDATE messages SET hidden_at=? WHERE id IN (?" + strings.Repeat(",?", len(messageIDs)-1) + ")")
	if err != nil {
		return err
	}
	defer stmt.Close()

	var hiddenAt *time.Time
	if !visible {
		now := time.Now()
		hiddenAt = &now
	} else {
		hiddenAt = nil
	}

	args := make([]interface{}, len(messageIDs)+1)
	args[0] = hiddenAt
	for i, id := range messageIDs {
		args[i+1] = id
	}

	if _, err = stmt.Exec(args...); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	return nil
}

// GetMessagesCount will return the number of messages of the server's own chat.
func (r *SqlChatMessageRepository) GetMessagesCount() int64 {
	query := `SELECT COUNT(*) FROM messages WHERE channel_id = ''`
	rows, err := r.datastore.DB.Query(query)
	if err != nil || rows.Err() != nil {
		return 0
	}
	defer rows.Close()
	var count int64
	for rows.Next() {
		if err := rows.Scan(&count); err != nil {
			return 0
		}
	}
	return count
}

// GetChannelHistory implements ChatMessageRepository.
func (r *SqlChatMessageRepository) GetChannelHistory(channelID string) ([]events.UserMessageEvent, error) {
	rows, err := r.datastore.GetQueries().GetVisibleChannelMessages(context.Background(), db.GetVisibleChannelMessagesParams{
		ChannelID: channelID,
		Limit:     maxBacklogNumber,
	})
	if err != nil {
		return nil, err
	}

	history := make([]events.UserMessageEvent, len(rows))
	for i, row := range rows {
		history[i] = events.UserMessageEvent{
			Event: events.Event{
				Type:      events.MessageSent,
				ID:        row.ID,
				Timestamp: row.Timestamp.Time,
				ChannelID: channelID,
			},
			UserEvent: events.UserEvent{User: &models.User{
				ID:            row.UserID,
				DisplayName:   row.DisplayName,
				DisplayColor:  int(row.DisplayColor),
				CreatedAt:     row.CreatedAt.Time,
				Authenticated: row.AuthenticatedAt.Valid,
				PreviousNames: []string{},
			}},
			MessageEvent: events.MessageEvent{Body: row.Body.String, RawBody: row.Body.String},
		}
	}
	slices.Reverse(history)
	return history, nil
}

// SetChannelMessageVisibility implements ChatMessageRepository.
func (r *SqlChatMessageRepository) SetChannelMessageVisibility(channelID string, messageIDs []string, visible bool) ([]string, error) {
	if channelID == models.MainChannelID {
		defer r.historyCache.clear()
	}

	var hiddenAt sql.NullTime
	if !visible {
		hiddenAt = sql.NullTime{Time: time.Now(), Valid: true}
	}

	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	return r.datastore.GetQueries().SetChannelMessagesHidden(context.Background(), db.SetChannelMessagesHiddenParams{
		HiddenAt:  hiddenAt,
		ChannelID: channelID,
		Ids:       messageIDs,
	})
}

// GetChannelsOfMessages implements ChatMessageRepository.
func (r *SqlChatMessageRepository) GetChannelsOfMessages(messageIDs []string) (map[string]string, error) {
	rows, err := r.datastore.GetQueries().GetChannelsOfMessages(context.Background(), messageIDs)
	if err != nil {
		return nil, err
	}
	channels := make(map[string]string, len(rows))
	for _, row := range rows {
		channels[row.ID] = row.ChannelID
	}
	return channels, nil
}

// GetWrittenBy returns what a user wrote in any chat and is still stored, the
// oldest first.
func (r *SqlChatMessageRepository) GetWrittenBy(userID string) ([]WrittenMessage, error) {
	rows, err := r.datastore.GetQueries().GetMessagesWrittenBy(context.Background(), nullString(&userID))
	if err != nil {
		return nil, err
	}
	messages := make([]WrittenMessage, 0, len(rows))
	for _, row := range rows {
		channel := row.Channel
		if row.ChannelID == models.MainChannelID {
			channel = models.MainChannelHandle
		}
		messages = append(messages, WrittenMessage{Channel: channel, Body: row.Body.String, Timestamp: row.Timestamp.Time, Hidden: row.HiddenAt.Valid})
	}
	return messages, nil
}
