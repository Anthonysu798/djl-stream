package chatmessagerepository

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The pool holds one connection. A failed call that keeps its transaction open
// would block every later use of the database.
func TestFailedVisibilityChangeLeavesDatabaseUsable(t *testing.T) {
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	if _, err := ds.DB.Exec(`DROP TABLE messages`); err != nil {
		t.Fatal(err)
	}

	if err := New(ds).SetMessageVisibilityForMessageIDs([]string{"id"}, false); err == nil {
		t.Fatal("the call reported success without a messages table")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := ds.DB.PingContext(ctx); err != nil {
		t.Fatal("the database is unusable after the failed call:", err)
	}
}

func newRepository(t *testing.T) (ChatMessageRepository, *datastore.Datastore) {
	t.Helper()
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	for _, id := range []string{"ann", "blocked"} {
		if _, err := ds.DB.Exec(`INSERT INTO users(id, display_name, display_color, previous_names, created_at) VALUES (?, ?, 1, ?, CURRENT_TIMESTAMP)`, id, id, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ds.DB.Exec(`UPDATE users SET disabled_at = CURRENT_TIMESTAMP WHERE id = 'blocked'`); err != nil {
		t.Fatal(err)
	}
	return New(ds), ds
}

func write(r ChatMessageRepository, channelID, id, userID string, at time.Time) {
	r.SaveUserMessage(events.UserMessageEvent{
		Event:        events.Event{ID: id, Type: events.MessageSent, Timestamp: at, ChannelID: channelID},
		UserEvent:    events.UserEvent{User: &models.User{ID: userID}},
		MessageEvent: events.MessageEvent{Body: id},
	})
}

func TestChannelsHaveTheirOwnHistory(t *testing.T) {
	r, _ := newRepository(t)
	now := time.Now()
	for i := range maxBacklogNumber + 5 {
		write(r, "red", fmt.Sprint("red", i), "ann", now.Add(time.Duration(i)*time.Second))
	}
	write(r, "red", "red-blocked", "blocked", now.Add(time.Hour))
	write(r, "blue", "blue1", "ann", now)
	write(r, models.MainChannelID, "own1", "ann", now)
	r.SaveEvent("action", nil, "action", events.ChatActionSent, nil, now, nil, nil, nil, nil)

	red, err := r.GetChannelHistory("red")
	if err != nil || len(red) != maxBacklogNumber || red[0].ID != "red5" || red[len(red)-1].ID != fmt.Sprint("red", maxBacklogNumber+4) {
		t.Fatalf("red has %d messages: %v", len(red), err)
	}
	if message := red[0]; message.ChannelID != "red" || message.User.DisplayName != "ann" || message.Body != "red5" || !message.Timestamp.Equal(now.Add(5*time.Second)) {
		t.Errorf("a message is %+v by %+v", message, message.User)
	}

	// Reading and changing messages of a channel changes nothing here.
	for range 2 {
		if history, moderation := r.GetChatHistory(), r.GetChatModerationHistory(); len(history) != 1 || len(moderation) != 1 {
			t.Errorf("the server's own chat has %d messages, and %d for moderation", len(history), len(moderation))
		}
		write(r, "red", "red-later", "ann", now)
	}
	if messages, err := r.GetMessagesFromUser("ann"); err != nil || len(messages) != 1 || messages[0].ID != "own1" {
		t.Errorf("ann wrote %v in the server's own chat: %v", messages, err)
	}
	if count := r.GetMessagesCount(); count != 2 {
		t.Errorf("the server's own chat has %d messages and actions", count)
	}
	// For somebody who is blocked, all of them.
	if ids, err := r.GetMessageIdsForUserID("ann"); err != nil || len(ids) != maxBacklogNumber+8 {
		t.Errorf("ann wrote %d messages in all channels: %v", len(ids), err)
	}
}

func TestVisibilityStaysWithinAChannel(t *testing.T) {
	r, _ := newRepository(t)
	now := time.Now()
	write(r, "red", "red1", "ann", now)
	write(r, "red", "red2", "ann", now.Add(time.Second))
	write(r, "blue", "blue1", "ann", now)
	write(r, models.MainChannelID, "own1", "ann", now)
	count := func(channelID string) int {
		history, err := r.GetChannelHistory(channelID)
		if err != nil {
			t.Fatal(err)
		}
		return len(history)
	}

	all := []string{"red1", "blue1", "own1", "missing"}
	channels, err := r.GetChannelsOfMessages(all)
	if err != nil || !maps.Equal(channels, map[string]string{"red1": "red", "blue1": "blue"}) {
		t.Errorf("the channels are %v: %v", channels, err)
	}
	for _, ids := range [][]string{nil, {"blue1", "own1"}} {
		if changed, err := r.SetChannelMessageVisibility("red", ids, false); err != nil || len(changed) != 0 {
			t.Errorf("%v: changed %v: %v", ids, changed, err)
		}
	}
	if changed, err := r.SetChannelMessageVisibility("red", all, false); err != nil || !slices.Equal(changed, []string{"red1"}) {
		t.Errorf("changed %v: %v", changed, err)
	}
	if count("red") != 1 || count("blue") != 1 || count(models.MainChannelID) != 1 {
		t.Error("the wrong messages are hidden")
	}
	if changed, err := r.SetChannelMessageVisibility("red", all, true); err != nil || len(changed) != 1 || count("red") != 2 {
		t.Errorf("showing it again changed %v: %v", changed, err)
	}

	// The moderation page has a cache, which has to notice.
	r.GetChatModerationHistory()
	if _, err := r.SetChannelMessageVisibility(models.MainChannelID, all, false); err != nil {
		t.Fatal(err)
	}
	if message := r.GetChatModerationHistory()[0].(events.UserMessageEvent); message.HiddenAt == nil {
		t.Error("the moderation history still shows a hidden message as visible")
	}
}
