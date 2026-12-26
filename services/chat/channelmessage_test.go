package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
)

// fakeRooms stands in for the service that knows the channels.
type fakeRooms struct {
	mu      sync.Mutex
	rooms   map[string]models.ChatSettings
	members map[memberKey]models.ChatMember
	lookups map[string]int
}

func (f *fakeRooms) ChatRoom(channelID string) (*models.ChatRoom, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lookups[channelID]++
	settings, ok := f.rooms[channelID]
	if !ok {
		return nil, models.ErrChannelNotFound
	}
	return &models.ChatRoom{ChannelID: channelID, Handle: channelID, Settings: settings}, nil
}

func (f *fakeRooms) ChatMember(channelID, userID string) (*models.ChatMember, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lookups[channelID+"/"+userID]++
	member, ok := f.members[memberKey{channelID, userID}]
	if !ok {
		return nil, models.ErrAccountNotFound
	}
	return &member, nil
}

func (f *fakeRooms) set(channelID string, change func(*models.ChatSettings)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	settings := f.rooms[channelID]
	change(&settings)
	f.rooms[channelID] = settings
}

func (f *fakeRooms) setMember(channelID, userID string, change func(*models.ChatMember)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	member := f.members[memberKey{channelID, userID}]
	change(&member)
	f.members[memberKey{channelID, userID}] = member
}

func (f *fakeRooms) lookedUp(what string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lookups[what]
}

// fakeActivity counts what is reported about accounts.
type fakeActivity struct {
	models.Activity
	mu      sync.Mutex
	chatted map[string]int
}

func (f *fakeActivity) Chatted(accountID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chatted[accountID]++
}

func (f *fakeActivity) count(accountID string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chatted[accountID]
}

type channelFixture struct {
	*Service
	t        *testing.T
	rooms    *fakeRooms
	activity *fakeActivity
}

// newChannels is a chat service with the channels red and blue, which have no
// rules yet.
func newChannels(t *testing.T) *channelFixture {
	t.Helper()
	// Not in memory, because every connection to that has a database of its own.
	s := newStoredService(t, filepath.Join(t.TempDir(), "chat.db"))
	settings := models.DefaultChatSettings()
	settings.Protection = models.ChatProtectionOff
	f := &channelFixture{
		Service:  s,
		t:        t,
		rooms:    &fakeRooms{rooms: map[string]models.ChatSettings{"red": settings, "blue": settings}, members: map[memberKey]models.ChatMember{}, lookups: map[string]int{}},
		activity: &fakeActivity{chatted: map[string]int{}},
	}
	s.rooms, s.activity = f.rooms, f.activity
	return f
}

// person signs up somebody who may chat everywhere, and returns their token.
func (f *channelFixture) person(name string, change ...func(*models.ChatMember)) (user *models.User, token string) {
	f.t.Helper()
	user, token, err := f.userRepository.CreateAnonymousUser(name)
	if err != nil {
		f.t.Fatal(err)
	}
	for _, channelID := range []string{"red", "blue"} {
		f.rooms.setMember(channelID, user.ID, func(member *models.ChatMember) {
			*member = models.ChatMember{
				AccountID: "account-" + name, Username: name, Level: 3, MayChat: true,
				AccountCreatedAt: time.Now().Add(-24 * time.Hour),
			}
			for _, apply := range change {
				apply(member)
			}
		})
	}
	return user, token
}

// enter connects somebody without a socket.
func (f *channelFixture) enter(channelID, token string) *Client {
	f.t.Helper()
	user, err := f.channelVisitor(channelID, token)
	if err != nil {
		f.t.Fatal(err)
	}
	kind := memberSocket
	if user == nil {
		kind = guestSocket
	}
	c := &Client{
		server: f.Service, User: user, accessToken: token, send: make(chan []byte, 256),
		channelClient: channelClient{channelID: channelID, place: newSeat(kind, []string{""})},
	}
	f.mu.Lock()
	c.Id = f.seq
	f.seq++
	f.mu.Unlock()
	f.admit(c.place)
	f.tellRoom(c, true)
	f.channels.enter(c)
	return c
}

type received struct {
	Type       string
	Code       string
	RetryAfter int
	Needed     int
	CanChat    bool
	Role       string
	Until      *time.Time
	Body       string
	Channel    string
	User       map[string]any
	Ids        []string
	Rules      map[string]any
}

// all returns what a client without a socket got since the last call.
func (c *Client) all(t *testing.T) []received {
	t.Helper()
	var result []received
	for range len(c.send) {
		var event received
		data := <-c.send
		if err := json.Unmarshal(data, &event); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		result = append(result, event)
	}
	return result
}

func chatFrame(body string) []byte {
	data, _ := json.Marshal(map[string]string{"type": "CHAT", "body": body})
	return data
}

// says sends a message and returns why it was refused, or "" when everybody got
// it.
func (f *channelFixture) says(c *Client, body string) received {
	f.t.Helper()
	c.all(f.t)
	f.channelFrameReceived(c, chatFrame(body))
	for _, event := range c.all(f.t) {
		if event.Type == events.ChatRefused {
			return event
		}
		if event.Type == events.MessageSent {
			return received{}
		}
	}
	f.t.Errorf("%q was neither refused nor sent", body)
	return received{}
}

func TestWhoMayWriteInAChannel(t *testing.T) {
	followed := func(ago time.Duration) func(*models.ChatMember) {
		return func(member *models.ChatMember) {
			at := time.Now().Add(-ago)
			member.FollowedAt = &at
		}
	}
	banFor := func(left time.Duration) func(*models.ChatMember) {
		return func(member *models.ChatMember) {
			end := time.Now().Add(left)
			member.Banned, member.BannedUntil = true, &end
		}
	}

	for _, test := range []struct {
		name  string
		rules func(*models.ChatSettings)
		who   func(*models.ChatMember)
		want  received
		// moderators is whether the rule holds for them and the owner too.
		moderators bool
	}{
		{name: "anybody"},
		{name: "banned for good", who: func(m *models.ChatMember) { m.Banned = true }, want: received{Code: "banned"}},
		{name: "banned for an hour", who: banFor(time.Hour), want: received{Code: "banned", RetryAfter: 3600}},
		{name: "a ban that is over", who: banFor(-time.Minute)},
		{name: "suspended", who: func(m *models.ChatMember) { m.Suspended = true }, want: received{Code: "suspended"}, moderators: true},
		{name: "address not verified", who: func(m *models.ChatMember) { m.MayChat = false }, want: received{Code: "email_unverified"}, moderators: true},
		{
			name:  "not a follower",
			rules: func(s *models.ChatSettings) { s.FollowersOnlyMinutes = 0 },
			want:  received{Code: "followers_only"},
		},
		{
			name:  "a new follower",
			rules: func(s *models.ChatSettings) { s.FollowersOnlyMinutes = 0 },
			who:   followed(0),
		},
		{
			name:  "not a follower for long enough",
			rules: func(s *models.ChatSettings) { s.FollowersOnlyMinutes = 10 },
			who:   followed(5 * time.Minute),
			want:  received{Code: "followers_only", Needed: 10, RetryAfter: 300},
		},
		{
			name:  "a follower for long enough",
			rules: func(s *models.ChatSettings) { s.FollowersOnlyMinutes = 10 },
			who:   followed(11 * time.Minute),
		},
		{
			name:  "a young account",
			rules: func(s *models.ChatSettings) { s.MinAccountAgeMinutes = 25 * 60 },
			want:  received{Code: "account_age", Needed: 1500, RetryAfter: 3600},
		},
		{
			name:  "an account that is old enough",
			rules: func(s *models.ChatSettings) { s.MinAccountAgeMinutes = 23 * 60 },
		},
		{
			name:  "a low level",
			rules: func(s *models.ChatSettings) { s.MinLevel = 4 },
			want:  received{Code: "level", Needed: 4},
		},
		{
			name:  "the level",
			rules: func(s *models.ChatSettings) { s.MinLevel = 3 },
		},
	} {
		for _, role := range []models.ChatRole{"", models.ChatRoleModerator, models.ChatRoleOwner} {
			t.Run(fmt.Sprintf("%s %s", test.name, role), func(t *testing.T) {
				f := newChannels(t)
				if test.rules != nil {
					f.rooms.set("red", test.rules)
				}
				_, token := f.person("ann", func(member *models.ChatMember) {
					member.Role = role
					if test.who != nil {
						test.who(member)
					}
				})
				want := test.want
				if role != "" && !test.moderators {
					want = received{}
				}

				c := f.enter("red", token)
				state := c.all(t)[0]
				if state.Type != events.ChatRoom || state.Channel != "red" || state.CanChat != (want.Code == "") || state.Code != want.Code || state.Role != string(role) {
					t.Errorf("was told %+v", state)
				}
				if (state.Until != nil) != (want.Code == "banned" && want.RetryAfter > 0) {
					t.Errorf("until = %v", state.Until)
				}

				got := f.says(c, "hello there")
				if got.Code != want.Code || got.Needed != want.Needed || got.RetryAfter < want.RetryAfter-60 || got.RetryAfter > want.RetryAfter {
					t.Errorf("refused with %+v, want %+v", got, want)
				}
				history, err := f.ChannelHistory("red")
				if err != nil || len(history) != f.activity.count("account-ann") || (len(history) == 1) != (want.Code == "") {
					t.Errorf("stored %d messages, reported %d: %v", len(history), f.activity.count("account-ann"), err)
				}
			})
		}
	}
}

func TestWhatMayBeWrittenInAChannel(t *testing.T) {
	f := newChannels(t)
	f.rooms.set("red", func(s *models.ChatSettings) {
		s.AllowLinks = false
		s.BlockedWords = []string{"turnip"}
		s.Protection = models.ChatProtectionMedium
	})
	_, viewerToken := f.person("ann")
	_, ownerToken := f.person("olga", func(member *models.ChatMember) { member.Role = models.ChatRoleOwner })
	viewer, owner := f.enter("red", viewerToken), f.enter("red", ownerToken)

	long := strings.TrimSpace(strings.Repeat("höre ", 100))
	for _, test := range []struct {
		body, viewer, owner string
	}{
		{long, "", ""}, // 499 characters, more bytes.
		{long + " ab", "too_long", "too_long"},
		{"see example.com", "links", ""},
		{"some t.u.r.n.i.p for you", "blocked_word", ""},
		{"tur\u200bnip", "blocked_word", ""},
		{"tur<b></b>nip", "blocked_word", ""},
		{"WHY IS EVERYBODY SHOUTING IN HERE TODAY", "spam", ""},
		{"\u200b\u200b", "spam", "spam"},
		{"turned &#x202e;around", "spam", "spam"},
	} {
		// The rate has its own test.
		f.channels.memory = newMemory()
		if got := f.says(viewer, test.body); got.Code != test.viewer {
			t.Errorf("a viewer who writes %q: %+v", test.body, got)
		}
		if got := f.says(owner, test.body); got.Code != test.owner {
			t.Errorf("the owner who writes %q: %+v", test.body, got)
		}
	}

	// These are neither messages nor worth an answer.
	viewer.all(t)
	for _, data := range []string{
		string(chatFrame("  ")), string(chatFrame("<p></p>")), `{"type":"CHAT"}`, `{"type":"CHAT","body":5}`, `nonsense`, `null`,
		`{"type":"NAME_CHANGE","newName":"olga"}`, `{"type":"COLOR_CHANGE","newColor":2}`, `{"type":"PONG"}`,
	} {
		f.channelFrameReceived(viewer, []byte(data))
		if got := viewer.all(t); len(got) != 0 {
			t.Errorf("%s was answered with %+v", data, got)
		}
	}
	if name := f.userRepository.GetUserByToken(viewerToken).DisplayName; name != "ann" {
		t.Errorf("the name is now %q", name)
	}
}

func TestReadersCanNotWrite(t *testing.T) {
	f := newChannels(t)
	_, anonymous, err := f.userRepository.CreateAnonymousUser("anonymous")
	if err != nil {
		t.Fatal(err)
	}
	users := f.userRepository.GetUsersCount()
	for _, token := range []string{"", "a token that is over", anonymous} {
		c := f.enter("red", token)
		if state := c.all(t)[0]; state.CanChat || state.Code != "signed_out" || state.Rules["slowModeSeconds"] == nil {
			t.Errorf("token %q: %+v", token, state)
		}
		if c.User != nil {
			t.Errorf("token %q: shows up as %s", token, c.User.DisplayName)
		}
		for _, data := range []string{string(chatFrame("hello")), "nonsense", `{"type":"NAME_CHANGE","newName":"ann"}`} {
			f.channelFrameReceived(c, []byte(data))
			if got := c.all(t); len(got) != 1 || got[0].Type != events.ChatRefused || got[0].Code != "signed_out" {
				t.Errorf("token %q: %s was answered with %+v", token, data, got)
			}
		}
	}
	if history, _ := f.ChannelHistory("red"); len(history) != 0 || f.userRepository.GetUsersCount() != users {
		t.Error("a reader was stored")
	}
}

func TestLimitsAreForAPersonAndNotAConnection(t *testing.T) {
	f := newChannels(t)
	_, token := f.person("ann")
	_, otherToken := f.person("bob")
	now := time.Now()
	f.channels.now = func() time.Time { return now }
	first, second, elsewhere := f.enter("red", token), f.enter("red", token), f.enter("blue", token)
	other := f.enter("red", otherToken)

	f.rooms.set("red", func(s *models.ChatSettings) { s.SlowModeSeconds = 30 })
	f.channels.infos.forget("red")
	if got := f.says(first, "one"); got.Code != "" {
		t.Fatalf("the first message: %+v", got)
	}
	for _, c := range []*Client{first, second} {
		if got := f.says(c, "two"); got.Code != "slow_mode" || got.RetryAfter != 30 {
			t.Errorf("in slow mode: %+v", got)
		}
	}
	for _, c := range []*Client{other, elsewhere} {
		if got := f.says(c, "one"); got.Code != "" {
			t.Errorf("slow mode holds for somebody else, or in another channel: %+v", got)
		}
	}

	f.rooms.set("red", func(s *models.ChatSettings) { s.SlowModeSeconds = 0 })
	f.channels.infos.forget("red")
	f.channels.memory = newMemory()
	clients := []*Client{first, second, elsewhere}
	for i := range 10 {
		if got := f.says(clients[i%3], fmt.Sprint("message ", i)); got.Code != "" {
			t.Fatalf("message %d: %+v", i, got)
		}
	}
	for _, c := range clients {
		if got := f.says(c, "one more"); got.Code != "too_fast" || got.RetryAfter != 10 {
			t.Errorf("after too many: %+v", got)
		}
	}
	// Coming back is no way out, and waiting is.
	first.close()
	first = f.enter("red", token)
	if got := f.says(first, "one more"); got.Code != "too_fast" {
		t.Errorf("after coming back: %+v", got)
	}
	now = now.Add(messagesIn)
	if got := f.says(first, "one more"); got.Code != "" {
		t.Errorf("after waiting: %+v", got)
	}
}

func TestMemoryOfTalkers(t *testing.T) {
	const text = "a text that is long enough to be the same for many"
	settings := func(level models.ChatProtection) models.ChatSettings { return models.ChatSettings{Protection: level} }
	start := time.Now()
	type said struct {
		after         time.Duration
		who, where    string
		text          string
		refused       events.RefusalCode
		retryAfterMax time.Duration
	}

	for _, test := range []struct {
		name  string
		level models.ChatProtection
		lines []said
	}{
		{"repeating at medium", models.ChatProtectionMedium, []said{
			{0, "ann", "red", "lol", "", 0},
			{time.Second, "ann", "red", "LOL!!", "", 0},
			{2 * time.Second, "ann", "red", "looool", events.RefusedRepeated, 28 * time.Second},
			{3 * time.Second, "ann", "red", "something else", "", 0},
			{3 * time.Second, "ann", "blue", "lol", "", 0},
			{3 * time.Second, "bob", "red", "lol", "", 0},
			{31 * time.Second, "ann", "red", "lol", "", 0},
		}},
		{"repeating at high", models.ChatProtectionHigh, []said{
			{0, "ann", "red", text, "", 0},
			{30 * time.Second, "ann", "red", text + " 2", events.RefusedRepeated, 30 * time.Second},
			{61 * time.Second, "ann", "red", text + " 3", "", 0},
		}},
		{"repeating when it is off", models.ChatProtectionOff, []said{
			{0, "ann", "red", "lol", "", 0},
			{0, "ann", "red", "lol", "", 0},
			{0, "ann", "red", "lol", "", 0},
			{0, "ann", "red", "lol", "", 0},
		}},
		{"the same text of many at high", models.ChatProtectionHigh, []said{
			{0, "a", "red", text, "", 0},
			{time.Second, "b", "red", text + "!", "", 0},
			{2 * time.Second, "c", "red", strings.ToUpper(text), "", 0},
			{3 * time.Second, "d", "red", text, events.RefusedRepeated, time.Minute},
			{3 * time.Second, "d", "blue", text, "", 0},
			{64 * time.Second, "d", "red", text, "", 0},
		}},
		{"a cheer of many", models.ChatProtectionHigh, []said{
			{0, "a", "red", "Happy new year!", "", 0},
			{0, "b", "red", "Happy new year!", "", 0},
			{0, "c", "red", "Happy new year!", "", 0},
			{0, "d", "red", "Happy new year!", "", 0},
			{0, "e", "red", "Happy new year!", "", 0},
		}},
		{"the rate at high", models.ChatProtectionHigh, []said{
			{0, "ann", "red", "one", "", 0},
			{time.Second, "ann", "red", "two", "", 0},
			{2 * time.Second, "ann", "blue", "three", "", 0},
			{3 * time.Second, "ann", "red", "four", "", 0},
			{4 * time.Second, "ann", "red", "five", events.RefusedTooFast, 6 * time.Second},
			{10 * time.Second, "ann", "red", "five", "", 0},
			{10 * time.Second, "ann", "red", "six", events.RefusedTooFast, time.Second},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := newMemory()
			rooms := map[string]*channelRoom{"red": newChannelRoom("red"), "blue": newChannelRoom("blue")}
			for i, l := range test.lines {
				at := start.Add(l.after)
				refused := memory.talker(l.who, at).admit(rooms[l.where], line{at: at, channelID: l.where, userID: l.who, text: likeness(l.text)}, settings(test.level))
				switch {
				case (refused == nil) != (l.refused == ""), refused != nil && refused.code != l.refused:
					t.Errorf("line %d, %q: %+v, want %q", i, l.text, refused, l.refused)
				case refused != nil && (refused.wait <= 0 || refused.wait > l.retryAfterMax):
					t.Errorf("line %d: wait %s", i, refused.wait)
				}
			}
		})
	}
}

func TestQuietTalkersAreForgotten(t *testing.T) {
	memory := newMemory()
	start := time.Now()
	room := newChannelRoom("red")
	for i := range minTidyAt {
		id := fmt.Sprint(i)
		at := start
		if i < 10 {
			at = start.Add(slowestMode)
		}
		memory.talker(id, at).admit(room, line{at: at, channelID: "red", userID: id, text: id}, models.ChatSettings{})
	}
	memory.talker("another", start.Add(slowestMode+time.Second))
	if len(memory.talkers) != 11 {
		t.Errorf("there are %d", len(memory.talkers))
	}
}

func TestLookupsAreKeptUntilSomethingChanges(t *testing.T) {
	f := newChannels(t)
	user, token := f.person("ann")
	c := f.enter("red", token)
	for i := range 5 {
		f.says(c, fmt.Sprint("message ", i))
	}
	if rooms, members := f.rooms.lookedUp("red"), f.rooms.lookedUp("red/"+user.ID); rooms != 1 || members != 1 {
		t.Errorf("looked up the room %d times and the member %d times", rooms, members)
	}

	f.rooms.set("red", func(s *models.ChatSettings) { s.MinLevel = 10; s.Rules = "Be kind." })
	f.RoomChanged("red")
	eventually(t, func() bool {
		for _, event := range c.all(t) {
			if event.Type == events.ChatRoom {
				return !event.CanChat && event.Code == "level" && event.Rules["minLevel"] == 10.0 && event.Rules["rules"] == "Be kind."
			}
		}
		return false
	})

	f.rooms.setMember("red", user.ID, func(member *models.ChatMember) { member.Role = models.ChatRoleModerator })
	f.MemberChanged("red", user.ID)
	eventually(t, func() bool {
		for _, event := range c.all(t) {
			if event.Type == events.ChatRoom {
				return event.CanChat && event.Role == "moderator"
			}
		}
		return false
	})

	// Something about the person, which is the same in every channel.
	f.rooms.setMember("red", user.ID, func(member *models.ChatMember) { member.MayChat = false })
	f.PersonChanged(user.ID)
	eventually(t, func() bool {
		for _, event := range c.all(t) {
			if event.Type == events.ChatRoom {
				return !event.CanChat && event.Code == "email_unverified"
			}
		}
		return false
	})
}

// What was looked up before a change may be old, and must not stay.
func TestACacheDoesNotKeepWhatChangedMeanwhile(t *testing.T) {
	cache := newShortCache[string, int](time.Hour)
	if got, _ := cache.get("a", func() (int, error) {
		cache.forget("a")
		return 1, nil
	}); got != 1 {
		t.Errorf("got %d", got)
	}
	if got, _ := cache.get("a", func() (int, error) { return 2, nil }); got != 2 {
		t.Errorf("got %d after a change", got)
	}
	if got, _ := cache.get("a", func() (int, error) { return 3, nil }); got != 2 {
		t.Errorf("got %d, which was not kept", got)
	}
}

func TestSomebodyIsToldWhenABanEnds(t *testing.T) {
	f := newChannels(t)
	end := time.Now().Add(150 * time.Millisecond)
	_, token := f.person("ann", func(member *models.ChatMember) { member.Banned, member.BannedUntil = true, &end })
	c := f.enter("red", token)
	if state := c.all(t)[0]; state.CanChat || state.Until == nil || !state.Until.Equal(end) {
		t.Errorf("at first: %+v", state)
	}
	eventually(t, func() bool {
		states := c.all(t)
		return len(states) == 1 && states[0].CanChat
	})
	if got := f.says(c, "back again"); got.Code != "" {
		t.Errorf("refused with %+v", got)
	}
}

func TestBlockedAndSignedOutPeopleCanNotGoOn(t *testing.T) {
	f := newChannels(t)
	_, token := f.person("ann")
	user, otherToken := f.person("bob")
	ann, bob := f.enter("red", token), f.enter("red", otherToken)

	// The token now belongs to somebody else, as after signing in elsewhere.
	if err := f.userRepository.SetAccessTokenToOwner(token, user.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.says(ann, "hello"); got.Code != "signed_out" {
		t.Errorf("with a token of somebody else: %+v", got)
	}

	if err := f.userRepository.SetEnabled(user.ID, false, ""); err != nil {
		t.Fatal(err)
	}
	ann.all(t)
	f.channelFrameReceived(bob, chatFrame("hello"))
	eventually(t, func() bool {
		got := bob.all(t)
		return len(got) > 0 && got[len(got)-1].Type == events.ErrorUserDisabled
	})
	if got := ann.all(t); len(got) != 0 {
		t.Errorf("others got %+v", got)
	}
}

func TestMessagesShowTheAccount(t *testing.T) {
	f := newChannels(t)
	user, token := f.person("ann", func(member *models.ChatMember) { member.Role = models.ChatRoleModerator; member.Level = 7 })
	if err := f.userRepository.SetModerator(user.ID, true); err != nil {
		t.Fatal(err)
	}
	// As can be done in the server's own chat.
	if err := f.userRepository.ChangeUsername(user.ID, "somebody famous"); err != nil {
		t.Fatal(err)
	}
	c := f.enter("red", token)
	c.all(t)
	f.channelFrameReceived(c, chatFrame("hello **there**"))
	sent := c.all(t)
	if len(sent) != 1 {
		t.Fatalf("got %+v", sent)
	}

	history, err := f.ChannelHistory("red")
	if err != nil || len(history) != 1 {
		t.Fatalf("%d messages: %v", len(history), err)
	}
	data, _ := json.Marshal(history[0])
	var stored received
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatal(err)
	}

	for where, event := range map[string]received{"sent": sent[0], "stored": stored} {
		if event.Type != "CHAT" || event.Body != "<p>hello <strong>there</strong></p>" {
			t.Errorf("%s: %+v", where, event)
		}
		who := event.User
		if who["id"] != user.ID || who["displayName"] != "ann" || who["level"] != 7.0 || who["role"] != "moderator" {
			t.Errorf("%s: by %v", where, who)
		}
		if _, ok := who["scopes"]; ok || len(who["previousNames"].([]any)) != 0 || who["nameChangedAt"] != nil {
			t.Errorf("%s: has something of the server's own chat: %v", where, who)
		}
	}
}

func TestOnlyMessagesOfTheChannelAreHidden(t *testing.T) {
	f := newChannels(t)
	_, token := f.person("ann")
	red, blue := f.enter("red", token), f.enter("blue", token)
	own := f.join(1000, token)
	f.says(red, "in red")
	f.says(blue, "in blue")
	own.receives(hello)

	id := func(channelID string) string {
		history, err := f.chatMessageRepository.GetChannelHistory(channelID)
		if err != nil {
			t.Fatal(err)
		}
		if len(history) == 0 {
			return ""
		}
		return history[0].ID
	}
	redID, blueID, ownID := id("red"), id("blue"), id(models.MainChannelID)
	if redID == "" || blueID == "" || ownID == "" {
		t.Fatal("a message was not stored")
	}
	hidden := func(c *Client) []string {
		var ids []string
		for _, event := range c.all(t) {
			if event.Type == events.VisibiltyUpdate {
				ids = append(ids, event.Ids...)
			}
		}
		return ids
	}

	if err := f.HideChannelMessages("red", []string{redID, blueID, ownID, "missing"}, false); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(hidden(red), hidden(blue), hidden(own)); got != fmt.Sprint([]string{redID}, []string{}, []string{}) {
		t.Errorf("told %s", got)
	}
	if id("red") != "" || id("blue") == "" || id(models.MainChannelID) == "" {
		t.Error("the wrong messages are hidden")
	}

	// A moderator of the server's own chat has no say in a channel.
	if err := f.SetOwnMessagesVisibility([]string{ownID, blueID}, false, nil); !errors.Is(err, ErrNotOwnMessages) || id("blue") == "" || id(models.MainChannelID) == "" {
		t.Errorf("a moderator of the server's own chat: %v", err)
	}
	if got := fmt.Sprint(hidden(red), hidden(blue), hidden(own)); got != "[] [] []" {
		t.Errorf("told %s", got)
	}

	// The admin does, and every room hears about its own.
	if err := f.SetMessagesVisibility([]string{redID, blueID, ownID, "missing"}, false, nil); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(hidden(red), hidden(blue), hidden(own)); got != fmt.Sprint([]string{redID}, []string{blueID}, []string{ownID, "missing"}) {
		t.Errorf("told %s", got)
	}
}

func eventually(t *testing.T, condition func() bool) {
	t.Helper()
	if !waitForCondition(20*time.Second, condition) {
		t.Fatal("did not happen in time")
	}
}
