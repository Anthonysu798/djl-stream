package chat

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The pool holds one connection. A failed prune that keeps its transaction open
// would block every later use of the database.
func TestFailedPruneLeavesDatabaseUsable(t *testing.T) {
	ds, err := datastore.SetupPersistence(filepath.Join(t.TempDir(), "test.db"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ds.DB.Close() })
	if _, err := ds.DB.Exec(`DROP TABLE messages`); err != nil {
		t.Fatal(err)
	}

	New(Deps{Datastore: ds}).runPruner()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := ds.DB.PingContext(ctx); err != nil {
		t.Fatal("the database is unusable after a failed prune:", err)
	}
}

func TestPrunerKeepsWhatIsRecentInEveryChannel(t *testing.T) {
	f := newChannels(t)
	user, _ := f.person("ann")
	for _, channelID := range []string{"red", "blue", models.MainChannelID} {
		for id, age := range map[string]time.Duration{"old": (maxBacklogHours + 1) * time.Hour, "recent": time.Hour} {
			f.chatMessageRepository.SaveUserMessage(events.UserMessageEvent{
				Event:     events.Event{ID: id + " " + channelID, Type: events.MessageSent, Timestamp: time.Now().Add(-age), ChannelID: channelID},
				UserEvent: events.UserEvent{User: user},
			})
		}
	}

	f.runPruner()
	for _, channelID := range []string{"red", "blue", models.MainChannelID} {
		history, err := f.chatMessageRepository.GetChannelHistory(channelID)
		if err != nil || len(history) != 1 || history[0].ID != "recent "+channelID {
			t.Errorf("%q has %v: %v", channelID, history, err)
		}
	}
}
