package accountrepository

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
)

// reported is an account with everything that a record holds.
func reported(t *testing.T, r *Repository) (alice *models.Account, channelID string) {
	t.Helper()
	alice, bob := create(t, r, "alice"), create(t, r, "bob")
	channelID, _ = r.ChannelID(alice.ID)
	now := time.Now().UTC()
	if _, err := r.CreateSession(models.AccountSession{
		AccountID: alice.ID, CreatedAt: now.Add(-time.Hour), LastSeenAt: now, ExpiresAt: now.Add(time.Hour), UserAgent: "a browser", IPAddress: "203.0.113.7",
	}, "hash of a token", "hash of alice"); err != nil {
		t.Fatal(err)
	}
	if err := r.SetProfile(alice.ID, "I stream", []models.SocialHandle{{Platform: "web", URL: "https://alice.example"}}); err != nil {
		t.Fatal(err)
	}
	r.mustExec(t, `UPDATE channels SET title = 'My title', tags = '["one"]', category_id = 'music' WHERE id = ?`, channelID)
	r.mustExec(t, "INSERT INTO broadcasts (id, channel_id, title, started_at, ip_address) VALUES ('b1', ?, 'A broadcast', ?, '203.0.113.8, 2001:db8::1')", channelID, now)
	r.mustExec(t, "INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, details, created_at, broadcast_id) VALUES ('r1', ?, ?, ?, 'minors', 'Look', ?, 'b1')", channelID, alice.ID, bob.ID, now)
	r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, channel_id, timestamp) VALUES ('m1', ?, 'in the channel', 'CHAT', ?, ?)", bob.UserID, channelID, now)
	r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, channel_id, timestamp) VALUES ('m2', ?, 'on main', 'CHAT', '', ?)", alice.UserID, now.Add(-time.Minute))
	r.mustExec(t, "INSERT INTO messages (id, user_id, body, eventType, channel_id, timestamp) VALUES ('m3', ?, 'not about alice', 'CHAT', '', ?)", bob.UserID, now)
	// Bob chats under the name of Alice.
	r.mustExec(t, "UPDATE users SET display_name = 'alice' WHERE id = ?", bob.UserID)
	return alice, channelID
}

func (r *Repository) onlyRecord(t *testing.T) (*models.AccountRecord, Snapshot, string) {
	t.Helper()
	records, total, err := r.Records(0, 10)
	if err != nil || total != 1 || len(records) != 1 {
		t.Fatalf("%d records: %+v, %v", total, records, err)
	}
	_, content, err := r.Record(records[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot Snapshot
	if err := json.Unmarshal(content, &snapshot); err != nil {
		t.Fatal(err)
	}
	return &records[0], snapshot, string(content)
}

func TestSuspensionLeavesARecord(t *testing.T) {
	r := newRepository(t)
	alice, channelID := reported(t, r)
	if err := r.Suspend(alice, "broke the rules"); err != nil {
		t.Fatal(err)
	}
	record, snapshot, content := r.onlyRecord(t)
	if record.Username != "alice" || record.AccountID != alice.ID || record.Kind != models.RecordSafety || record.Cause != models.RecordOfSuspension || record.Note != "broke the rules" || !record.HasAccount {
		t.Errorf("record = %+v", record)
	}
	if days := record.KeepUntil.Sub(record.CreatedAt).Hours() / 24; days != 30 {
		t.Errorf("kept for %v days", days)
	}

	if a := snapshot.Account; a.Username != "alice" || a.Email != "alice@example.org" || a.Bio != "I stream" || len(a.Links) != 1 || a.SignedUpAt.IsZero() {
		t.Errorf("account = %+v", a)
	}
	if c := snapshot.Channel; c.ID != channelID || c.Title != "My title" || c.Category != "Music" || len(c.Tags) != 1 {
		t.Errorf("channel = %+v", c)
	}
	if len(snapshot.Sessions) != 1 || snapshot.Sessions[0].IPAddress != "203.0.113.7" || snapshot.Sessions[0].Browser != "a browser" || snapshot.Sessions[0].LastSeenAt.IsZero() {
		t.Errorf("sessions = %+v", snapshot.Sessions)
	}
	if len(snapshot.Broadcasts) != 1 || snapshot.Broadcasts[0].Title != "A broadcast" || strings.Join(snapshot.Broadcasts[0].IPAddresses, "+") != "203.0.113.8+2001:db8::1" {
		t.Errorf("broadcasts = %+v", snapshot.Broadcasts)
	}
	if len(snapshot.Reports) != 1 || snapshot.Reports[0].Reporter != "bob" || snapshot.Reports[0].BroadcastID != "b1" {
		t.Errorf("reports = %+v", snapshot.Reports)
	}
	if len(snapshot.Messages) != 2 || snapshot.Messages[0].Text != "in the channel" || snapshot.Messages[0].Channel != "alice" || snapshot.Messages[0].Author != "alice" || snapshot.Messages[0].AuthorUsername != "bob" || snapshot.Messages[1].Channel != "main" {
		t.Errorf("messages = %+v", snapshot.Messages)
	}

	// Nothing that opens a door.
	var streamKey string
	if err := r.datastore.DB.QueryRow("SELECT stream_key FROM channels WHERE id = ?", channelID).Scan(&streamKey); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{streamKey, models.HashChannelStreamKey(streamKey), "hash of alice", "hash of a token"} {
		if strings.Contains(content, secret) {
			t.Errorf("the record has a secret: %s", secret)
		}
	}

	// Only the reason is new.
	if err := r.Suspend(alice, "another reason"); err != nil {
		t.Fatal(err)
	}
	r.onlyRecord(t)
}

func TestWhichDeletionLeavesARecord(t *testing.T) {
	for name, test := range map[string]struct {
		prepare func(*testing.T, *Repository, *models.Account)
		want    int
	}{
		"an open report": {func(*testing.T, *Repository, *models.Account) {}, 1},
		"handled reports": {func(t *testing.T, r *Repository, _ *models.Account) {
			r.mustExec(t, "UPDATE channel_reports SET resolved_at = created_at")
		}, 0},
		"a report about somebody else": {func(t *testing.T, r *Repository, alice *models.Account) {
			r.mustExec(t, "UPDATE channel_reports SET reporter_id = ?, account_id = 'other'", alice.ID)
		}, 0},
		"an open report about a message in its chat": {func(t *testing.T, r *Repository, _ *models.Account) {
			r.mustExec(t, "UPDATE channel_reports SET account_id = 'other', message_id = 'm'")
		}, 0},
		"a suspended account": {func(t *testing.T, r *Repository, alice *models.Account) {
			r.mustExec(t, "DELETE FROM channel_reports")
			if err := r.Suspend(alice, "rude"); err != nil {
				t.Fatal(err)
			}
			r.mustExec(t, "DELETE FROM account_records")
		}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRepository(t)
			alice, _ := reported(t, r)
			test.prepare(t, r, alice)
			if _, err := r.Delete(alice); err != nil {
				t.Fatal(err)
			}
			records, total, err := r.Records(0, 10)
			if err != nil || total != test.want {
				t.Fatalf("records = %+v, %v", records, err)
			}
			if total == 1 && (records[0].Cause != models.RecordOfDeletion || records[0].HasAccount || records[0].Username != "alice") {
				t.Errorf("record = %+v", records[0])
			}
		})
	}
}

// It only has to say whose channel it is.
func TestRecordAboutCopyrightHasNoMessages(t *testing.T) {
	r := newRepository(t)
	alice, channelID := reported(t, r)
	r.mustExec(t, `INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, created_at, message_id, message_body)
		VALUES ('r2', ?, ?, 'b', 'spam', ?, 'm', 'a rude word')`, channelID, alice.ID, time.Now().UTC())
	for kind, messages := range map[models.RecordKind]int{models.RecordCopyright: 0, models.RecordSafety: 1} {
		record, err := r.KeepRecord(alice.ID, kind, "")
		if err != nil {
			t.Fatal(err)
		}
		_, content, err := r.Record(record.ID)
		if err != nil || strings.Count(string(content), "a rude word") != messages || !strings.Contains(string(content), "minors") {
			t.Errorf("the record about %s: %s, %v", kind, content, err)
		}
	}
}

func TestRecordsHaveAnEnd(t *testing.T) {
	r := newRepository(t)
	alice := create(t, r, "alice")
	copyright, err := r.KeepRecord(alice.ID, models.RecordCopyright, "claim 12")
	if err != nil {
		t.Fatal(err)
	}
	if want := copyright.CreatedAt.AddDate(0, 6, 0); !copyright.KeepUntil.Equal(want) {
		t.Errorf("a claim is kept until %v, not %v", copyright.KeepUntil, want)
	}
	other, err := r.KeepRecord(alice.ID, models.RecordOther, "")
	if err != nil {
		t.Fatal(err)
	}

	if deleted, err := r.DeleteExpiredRecords(other.KeepUntil.Add(-time.Second)); deleted != 0 || err != nil {
		t.Errorf("deleted %d records too early, %v", deleted, err)
	}
	if err := r.KeepRecordUntil(other.ID, other.KeepUntil.AddDate(1, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if deleted, err := r.DeleteExpiredRecords(copyright.KeepUntil); deleted != 1 || err != nil {
		t.Errorf("deleted %d records, %v", deleted, err)
	}
	if _, _, err := r.Record(copyright.ID); !errors.Is(err, models.ErrRecordNotFound) {
		t.Errorf("the record is still there, %v", err)
	}
	if err := r.DeleteRecord(other.ID); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := r.Records(0, 10); total != 0 {
		t.Errorf("%d records are left", total)
	}
	if _, err := r.KeepRecord("nobody", models.RecordOther, ""); !errors.Is(err, models.ErrAccountNotFound) {
		t.Errorf("a record of nobody: %v", err)
	}
}

func TestClearProfile(t *testing.T) {
	r := newRepository(t)
	alice, channelID := reported(t, r)
	if _, err := r.SetAvatar(alice.ID, "a.png"); err != nil {
		t.Fatal(err)
	}
	r.mustExec(t, `UPDATE channels SET chat_settings = '{"slowModeSeconds":5,"rules":"rude"}' WHERE id = ?`, channelID)
	r.mustExec(t, "UPDATE users SET display_name = 'rude', previous_names = 'ruder' WHERE id = ?", alice.UserID)
	before, err := r.ClearProfile(alice.ID)
	if err != nil || before.Avatar != "a.png" {
		t.Fatalf("before = %+v, %v", before, err)
	}
	after, _ := r.ByID(alice.ID)
	if after.Bio != "" || len(after.Links) != 0 || after.Avatar != "" || after.Banner != "" || after.Username != "alice" {
		t.Errorf("after = %+v", after)
	}
	var texts string
	if err := r.datastore.DB.QueryRow("SELECT title || tags || tags_key || (SELECT group_concat(title) FROM broadcasts WHERE channel_id = channels.id) FROM channels WHERE id = ?", channelID).Scan(&texts); err != nil || texts != "[]" {
		t.Errorf("the channel still says %q, %v", texts, err)
	}
	if err := r.datastore.DB.QueryRow("SELECT chat_settings || display_name || previous_names FROM channels, users WHERE channels.id = ? AND users.id = ?", channelID, alice.UserID).Scan(&texts); err != nil || texts != `{"slowModeSeconds":5,"rules":""}alice` {
		t.Errorf("the chat still says %q, %v", texts, err)
	}
}

func TestOpenReportsOutliveTheReporter(t *testing.T) {
	r := newRepository(t)
	_, channelID := reported(t, r)
	bob, err := r.ByUsername("bob")
	if err != nil {
		t.Fatal(err)
	}
	r.mustExec(t, "INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, created_at, resolved_at) SELECT 'r2', id, account_id, ?, 'spam', ?, ? FROM channels WHERE id = ?", bob.ID, time.Now().UTC(), time.Now().UTC(), channelID)
	if _, err := r.Delete(bob); err != nil {
		t.Fatal(err)
	}
	var left string
	if err := r.datastore.DB.QueryRow("SELECT group_concat(id || '=' || reporter_id || '=' || details) FROM channel_reports").Scan(&left); err != nil || left != "r1==Look" {
		t.Errorf("the reports are %q, %v", left, err)
	}
	if places := r.placesOf(t, bob.ID); len(places) != 0 {
		t.Errorf("bob is still in %v", places)
	}
}

// Messages are deleted after two hours, so the reports have the only copy.
func TestReportsAboutMessages(t *testing.T) {
	r := newRepository(t)
	alice, channelID := reported(t, r)
	bob, err := r.ByUsername("bob")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	about := func(id, where, author string, reporter *models.Account) {
		r.mustExec(t, "INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, created_at, message_id, message_body, message_at) VALUES (?, ?, ?, ?, 'hate', ?, 'm', 'words', ?)", id, where, author, reporter.ID, now, now)
	}
	r.mustExec(t, "DELETE FROM channel_reports")
	about("bob in the chat of alice", channelID, bob.ID, alice)
	about("bob on main", models.MainChannelID, bob.ID, alice)

	// They are not about alice, and stay when her channel is gone.
	if _, err := r.Delete(alice); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := r.Records(0, 10); total != 0 {
		t.Errorf("%d records of somebody nobody reported", total)
	}
	if err := r.Suspend(bob, "hate"); err != nil {
		t.Fatal(err)
	}
	_, snapshot, _ := r.onlyRecord(t)
	if len(snapshot.Reports) != 2 {
		t.Fatalf("reports = %+v", snapshot.Reports)
	}
	channels := map[string]bool{}
	for _, report := range snapshot.Reports {
		if report.Message == nil || report.Message.Text != "words" || report.Message.SentAt == nil || report.Reporter != "" {
			t.Fatalf("report = %+v", report)
		}
		channels[report.Message.Channel] = true
	}
	if !channels["main"] || !channels[""] {
		t.Errorf("the channels are %v", channels)
	}

	r.mustExec(t, "DELETE FROM account_records")
	if _, err := r.Delete(bob); err != nil {
		t.Fatal(err)
	}
	r.onlyRecord(t)
	var left int
	if err := r.datastore.DB.QueryRow("SELECT count(*) FROM channel_reports").Scan(&left); err != nil || left != 0 {
		t.Errorf("%d reports about nobody, %v", left, err)
	}
}
