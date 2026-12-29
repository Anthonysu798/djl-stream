package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pressly/goose/v3"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n)
	return err == nil
}

func gooseVersion(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var v int64
	err := db.QueryRow(`SELECT COALESCE(MAX(version_id), 0) FROM goose_db_version WHERE is_applied=1`).Scan(&v)
	if err != nil {
		return 0
	}
	return v
}

func columnExists(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	var name string
	err := db.QueryRow("SELECT name FROM pragma_table_info(?) WHERE name = ?", table, column).Scan(&name)
	return err == nil
}

func mustExec(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// TestRun_FreshDatabase verifies that Run on an empty database creates all
// expected tables and records the goose baseline migration.
func TestRun_FreshDatabase(t *testing.T) {
	db := openTestDB(t)

	if err := Run(db, t.TempDir()); err != nil {
		t.Fatalf("Run on fresh DB: %v", err)
	}

	expectedTables := []string{
		"datastore", "webhooks", "users", "user_access_tokens",
		"ap_followers", "ap_outbox", "ap_accepted_activities",
		"notifications", "messages", "auth", "ip_bans",
		"federated_servers",
		"ap_delivery_queue",
		"accounts", "account_sessions", "account_codes",
		"account_levels", "account_xp_days",
		"categories", "channels", "channel_follows",
		"channel_moderators", "channel_bans", "broadcasts",
		"channel_reports",
		"account_records", "admin_actions", "blocked_sources",
		"announcements", "announcement_recipients",
		"copyright_notices", "site_clock",
		"goose_db_version",
	}
	for _, name := range expectedTables {
		if !tableExists(t, db, name) {
			t.Errorf("expected table %q to exist after fresh migration", name)
		}
	}

	if !columnExists(t, db, "users", "disabled_reason") {
		t.Error("users table is missing disabled_reason column")
	}
	if !columnExists(t, db, "users", "timeout_until") {
		t.Error("users table is missing timeout_until column")
	}

	// Fresh installs should not have the legacy config table.
	if tableExists(t, db, "config") {
		t.Error("fresh install should not have legacy config table")
	}

	if v := gooseVersion(t, db); v != 17 {
		t.Errorf("goose version = %d, want 17", v)
	}

	if !columnExists(t, db, "federated_servers", "priority") {
		t.Error("federated_servers table is missing priority column")
	}

	if !columnExists(t, db, "notifications", "session") {
		t.Error("notifications table is missing session column")
	}

	if !columnExists(t, db, "messages", "channel_id") {
		t.Error("messages table is missing channel_id column")
	}
	if !columnExists(t, db, "broadcasts", "ip_address") {
		t.Error("broadcasts table is missing ip_address column")
	}
	for _, column := range []string{"has_to_confirm", "confirm_by"} {
		if !columnExists(t, db, "accounts", column) {
			t.Errorf("accounts table is missing %s column", column)
		}
	}
	if !columnExists(t, db, "channels", "search_engines") {
		t.Error("channels table is missing search_engines column")
	}
	for _, column := range []string{"broadcast_id", "urgent", "resolution", "account_id", "message_id", "message_body", "message_at", "message_hidden", "reporter_confirmed"} {
		if !columnExists(t, db, "channel_reports", column) {
			t.Errorf("channel_reports table is missing %s column", column)
		}
	}

	// Calling Run a second time should be a no-op (idempotent).
	if err := Run(db, t.TempDir()); err != nil {
		t.Fatalf("second Run: %v", err)
	}
}

// TestRun_LegacyDatabaseAtV9 verifies that an existing v9 install transitions
// to goose without invoking legacy migrations, then applies current migrations.
func TestRun_LegacyDatabaseAtV9(t *testing.T) {
	db := openTestDB(t)
	createV9Schema(t, db)

	// Snapshot a row count to verify the schema isn't altered.
	var tableCount int
	mustScan(t, db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table'`), &tableCount)

	if err := Run(db, t.TempDir()); err != nil {
		t.Fatalf("Run on v9 legacy DB: %v", err)
	}

	// Goose should record the latest migration.
	if v := gooseVersion(t, db); v != 17 {
		t.Errorf("goose version = %d, want 17", v)
	}

	// Config version should still be 9, the legacy bridge was not invoked.
	var version int
	mustScan(t, db.QueryRow(`SELECT value FROM config WHERE key='version'`), &version)
	if version != 9 {
		t.Errorf("config.version = %d, want 9", version)
	}

	// goose_db_version, federated_servers, the durable ActivityPub delivery
	// queue, the 12 tables of the platform, the 3 for its safety, the 2 of the
	// announcements, the one for copyright notices and the clock of the site are
	// added to a legacy schema.
	var newTableCount int
	mustScan(t, db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table'`), &newTableCount)
	if newTableCount != tableCount+22 {
		t.Errorf("table count changed from %d to %d (expected +21)", tableCount, newTableCount)
	}

	if !columnExists(t, db, "users", "disabled_reason") {
		t.Error("legacy users table is missing disabled_reason column")
	}
	if !columnExists(t, db, "users", "timeout_until") {
		t.Error("legacy users table is missing timeout_until column")
	}
}

// TestRun_LegacyDatabasePreV9 verifies that a pre-v9 install runs the legacy
// bridge to reach v9, then goose records the baseline.
func TestRun_LegacyDatabasePreV9(t *testing.T) {
	// The legacy migration code writes a backup file under the provided
	// backupDirectory; the test passes a temp dir so the side effect is
	// contained.

	db := openTestDB(t)

	// Create all v9 tables (the legacy code tolerates columns that already
	// exist — ALTERs become no-ops with warnings) but set config.version=7
	// so the bridge runs migrateToSchema8 and migrateToSchema9.
	createV9Schema(t, db)
	mustExec(t, db, `UPDATE config SET value = 7 WHERE key = 'version'`)

	if err := Run(db, t.TempDir()); err != nil {
		t.Fatalf("Run on v7 legacy DB: %v", err)
	}

	// Legacy bridge should have updated config.version to 9.
	var version int
	mustScan(t, db.QueryRow(`SELECT value FROM config WHERE key='version'`), &version)
	if version != 9 {
		t.Errorf("config.version = %d after legacy bridge, want 9", version)
	}

	// Goose should have recorded the latest migration.
	if v := gooseVersion(t, db); v != 17 {
		t.Errorf("goose version = %d, want 17", v)
	}
}

// TestRun_BackfillsLinkedIdentities verifies that the 00004 migration upgrades
// existing auth rows in place: token becomes auth_key, provider is set, and the
// IndieAuth/Fediverse freebies (profile_url / handle) are backfilled — so
// returning users keep their linked identity across the upgrade.
func TestRun_BackfillsLinkedIdentities(t *testing.T) {
	db := openTestDB(t)
	createV9Schema(t, db) // auth table here still has the old "token" column

	// Seed one identity per built-in provider, as a pre-goose install would.
	mustExec(t, db, `INSERT INTO auth(user_id, token, type) VALUES('u-indie', 'https://me.example.com', 'indieauth')`)
	mustExec(t, db, `INSERT INTO auth(user_id, token, type) VALUES('u-fedi', '@me@host.example', 'fediverse')`)

	if err := Run(db, t.TempDir()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// IndieAuth: auth_key carried over, provider=type, profile_url=auth_key,
	// no handle, consent off.
	var authKey, provider string
	var profileURL, handle sql.NullString
	var isPublic bool
	mustScan(t, db.QueryRow(`SELECT auth_key, provider, profile_url, handle, is_public FROM auth WHERE user_id='u-indie'`),
		&authKey, &provider, &profileURL, &handle, &isPublic)
	if authKey != "https://me.example.com" || provider != "indieauth" {
		t.Errorf("indieauth row: auth_key=%q provider=%q", authKey, provider)
	}
	if !profileURL.Valid || profileURL.String != "https://me.example.com" {
		t.Errorf("indieauth profile_url = %v, want the me URL", profileURL)
	}
	if handle.Valid {
		t.Errorf("indieauth handle should be NULL, got %q", handle.String)
	}
	if isPublic {
		t.Errorf("indieauth is_public = %v, want false", isPublic)
	}

	// Fediverse: handle backfilled from auth_key, no profile_url (resolved later).
	mustScan(t, db.QueryRow(`SELECT auth_key, provider, profile_url, handle, is_public FROM auth WHERE user_id='u-fedi'`),
		&authKey, &provider, &profileURL, &handle, &isPublic)
	if authKey != "@me@host.example" || provider != "fediverse" {
		t.Errorf("fediverse row: auth_key=%q provider=%q", authKey, provider)
	}
	if profileURL.Valid {
		t.Errorf("fediverse profile_url should be NULL, got %q", profileURL.String)
	}
	if !handle.Valid || handle.String != "@me@host.example" {
		t.Errorf("fediverse handle = %v, want the account", handle)
	}
}

// TestRun_UrgentReportsOfBefore verifies that 00012 sorts the reports that are
// there already.
func TestRun_UrgentReportsOfBefore(t *testing.T) {
	db := openTestDB(t)
	// Each connection to a database in memory gets one of its own.
	db.SetMaxOpenConns(1)
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 11); err != nil {
		t.Fatal(err)
	}
	for _, reason := range []string{"intimate", "minors", "spam"} {
		if _, err := db.Exec(`INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at) VALUES (?, 'c', 'r', ?, CURRENT_TIMESTAMP)`, reason, reason); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(t, db, `INSERT INTO broadcasts (id, channel_id, started_at) VALUES ('b', 'c', CURRENT_TIMESTAMP)`)
	if err := goose.Up(db, "."); err != nil {
		t.Fatal(err)
	}
	var urgent, address string
	mustScan(t, db.QueryRow(`SELECT group_concat(reason) FROM (SELECT reason FROM channel_reports WHERE urgent ORDER BY reason)`), &urgent)
	mustScan(t, db.QueryRow(`SELECT ip_address FROM broadcasts`), &address)
	if urgent != "intimate,minors" || address != "" {
		t.Errorf("urgent = %q, address = %q", urgent, address)
	}
	if err := goose.DownTo(db, ".", 11); err != nil {
		t.Errorf("going back: %v", err)
	}
	if columnExists(t, db, "channel_reports", "urgent") || tableExists(t, db, "account_records") {
		t.Error("going back left something behind")
	}
}

// TestRun_SearchEnginesOfChannels verifies that 00015 leaves the channels that are
// there already in search engines, and that new ones start without.
func TestRun_SearchEnginesOfChannels(t *testing.T) {
	db := openTestDB(t)
	// Each connection to a database in memory gets one of its own.
	db.SetMaxOpenConns(1)
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 14); err != nil {
		t.Fatal(err)
	}
	add := func(name string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash) VALUES (?1, ?1, ?1, ?1, ?1, ?1, '')`, name); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO channels (id, account_id, stream_key, stream_key_hash) VALUES (?1, ?1, ?1, ?1)`, name); err != nil {
			t.Fatal(err)
		}
	}
	add("before")
	if err := goose.UpTo(db, ".", 15); err != nil {
		t.Fatal(err)
	}
	add("after")
	var shown string
	mustScan(t, db.QueryRow(`SELECT group_concat(username) FROM channel_details WHERE search_engines`), &shown)
	if shown != "before" {
		t.Errorf("search engines may show %q, want only the channel of before", shown)
	}

	if err := goose.DownTo(db, ".", 14); err != nil {
		t.Fatalf("going back: %v", err)
	}
	var channels int
	mustScan(t, db.QueryRow(`SELECT count(*) FROM channel_details`), &channels)
	if columnExists(t, db, "channels", "search_engines") || channels != 2 {
		t.Errorf("going back left the column or lost channels, there are %d", channels)
	}
}

// createV9Schema creates the full v9 schema plus the legacy config table with
// version=9, simulating what an existing install looked like before goose.
func createV9Schema(t *testing.T, db *sql.DB) {
	t.Helper()

	mustExec(t, db, `CREATE TABLE config ("key" TEXT NOT NULL PRIMARY KEY, "value" TEXT)`)
	mustExec(t, db, `INSERT INTO config(key, value) VALUES('version', 9)`)

	mustExec(t, db, `CREATE TABLE datastore ("key" TEXT NOT NULL PRIMARY KEY, "value" BLOB, "timestamp" DATE DEFAULT CURRENT_TIMESTAMP NOT NULL)`)
	mustExec(t, db, `CREATE TABLE webhooks ("id" INTEGER PRIMARY KEY AUTOINCREMENT, "url" TEXT NOT NULL, "events" TEXT NOT NULL, "timestamp" DATETIME DEFAULT CURRENT_TIMESTAMP, "last_used" DATETIME)`)
	mustExec(t, db, `CREATE TABLE users ("id" TEXT NOT NULL, "display_name" TEXT NOT NULL, "display_color" INTEGER NOT NULL, "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP, "disabled_at" TIMESTAMP, "previous_names" TEXT DEFAULT '', "namechanged_at" TIMESTAMP, "authenticated_at" TIMESTAMP, "scopes" TEXT, "type" TEXT DEFAULT 'STANDARD', "last_used" DATETIME DEFAULT CURRENT_TIMESTAMP, PRIMARY KEY (id))`)
	mustExec(t, db, `CREATE TABLE user_access_tokens ("token" TEXT NOT NULL PRIMARY KEY, "user_id" TEXT NOT NULL, "timestamp" DATE DEFAULT CURRENT_TIMESTAMP NOT NULL)`)
	mustExec(t, db, `CREATE TABLE ap_followers ("iri" TEXT NOT NULL, "inbox" TEXT NOT NULL, "shared_inbox" TEXT, "name" TEXT, "username" TEXT NOT NULL, "image" TEXT, "request" TEXT NOT NULL, "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP, "approved_at" TIMESTAMP, "disabled_at" TIMESTAMP, "request_object" BLOB, "last_validated_at" TIMESTAMP, "first_validation_failure_at" TIMESTAMP, PRIMARY KEY (iri))`)
	mustExec(t, db, `CREATE TABLE ap_outbox ("iri" TEXT NOT NULL, "value" BLOB, "type" TEXT NOT NULL, "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP, "live_notification" BOOLEAN DEFAULT FALSE, PRIMARY KEY (iri))`)
	mustExec(t, db, `CREATE TABLE ap_accepted_activities ("id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, "iri" TEXT NOT NULL, "actor" TEXT NOT NULL, "type" TEXT NOT NULL, "timestamp" TIMESTAMP NOT NULL)`)
	mustExec(t, db, `CREATE TABLE notifications ("id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, "channel" TEXT NOT NULL, "destination" TEXT NOT NULL, "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`)
	mustExec(t, db, `CREATE TABLE messages ("id" TEXT NOT NULL, "user_id" TEXT, "body" TEXT, "eventType" TEXT, "hidden_at" DATETIME, "timestamp" DATETIME, "title" TEXT, "subtitle" TEXT, "image" TEXT, "link" TEXT, PRIMARY KEY (id))`)
	mustExec(t, db, `CREATE TABLE auth ("id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, "user_id" TEXT NOT NULL, "token" TEXT NOT NULL, "type" TEXT NOT NULL, "timestamp" DATE DEFAULT CURRENT_TIMESTAMP NOT NULL)`)
	mustExec(t, db, `CREATE TABLE ip_bans ("ip_address" TEXT NOT NULL PRIMARY KEY, "notes" TEXT, "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`)
}

func mustScan(t *testing.T, row *sql.Row, dest ...any) {
	t.Helper()
	if err := row.Scan(dest...); err != nil {
		t.Fatal(err)
	}
}

// TestRun_TimeStartsWithTheSiteClock verifies that 00016 gives nobody of before a time
// after which they are deleted, and that the clock can only hold a time.
func TestRun_TimeStartsWithTheSiteClock(t *testing.T) {
	db := openTestDB(t)
	// Each connection to a database in memory gets one of its own.
	db.SetMaxOpenConns(1)
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 13); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `INSERT INTO users (id, display_name, display_color, last_used) VALUES ('guest', 'a', 1, '2020-01-01 00:00:00'), ('member', 'c', 1, '2020-01-01 00:00:00')`)
	mustExec(t, db, `INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash) VALUES ('a', 'member', 'c', 'c', 'c', 'c', '')`)
	if err := goose.Up(db, "."); err != nil {
		t.Fatal(err)
	}
	var times, clock int
	mustScan(t, db.QueryRow(`SELECT (SELECT count(used_at) FROM users) + (SELECT count(confirm_by) + sum(has_to_confirm) FROM accounts)`), &times)
	mustScan(t, db.QueryRow(`SELECT seconds FROM site_clock WHERE cleaned_at IS NULL`), &clock)
	if times != 0 || clock != 0 {
		t.Errorf("there are %d times, and the clock says %d", times, clock)
	}
	for _, bad := range []string{"-1", "NULL", "'yesterday'", "3000000001"} {
		if _, err := db.Exec("UPDATE site_clock SET seconds = " + bad); err == nil {
			t.Errorf("the clock can say %s", bad)
		}
	}
	if err := goose.DownTo(db, ".", 13); err != nil {
		t.Errorf("going back: %v", err)
	}
	if columnExists(t, db, "accounts", "confirm_by") || columnExists(t, db, "users", "used_at") || tableExists(t, db, "site_clock") {
		t.Error("going back left something behind")
	}
}

// TestRun_ReportsKnowWhomTheyAreAbout verifies that 00017 finds the owner of the
// channel for the reports that are there already, and that going back leaves none
// that would look like one about the wrong person.
func TestRun_ReportsKnowWhomTheyAreAbout(t *testing.T) {
	db := openTestDB(t)
	db.SetMaxOpenConns(1)
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 13); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `INSERT INTO channels (id, account_id, stream_key, stream_key_hash) VALUES ('c', 'a', 'k', 'h')`)
	mustExec(t, db, `INSERT INTO channel_reports (id, channel_id, reporter_id, reason, details, created_at, urgent, broadcast_id) VALUES ('old', 'c', 'r', 'minors', 'Look', CURRENT_TIMESTAMP, 1, 'b')`)
	mustExec(t, db, `INSERT INTO accounts (id, user_id, username, username_key, email, email_key, password_hash, email_verified_at) VALUES
		('yes', 'u1', 'yes', 'yes', 'yes', 'yes', '', CURRENT_TIMESTAMP), ('no', 'u2', 'no', 'no', 'no', 'no', '', NULL)`)
	mustExec(t, db, `INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at) VALUES ('from yes', 'c', 'yes', 'spam', CURRENT_TIMESTAMP), ('from no', 'c', 'no', 'spam', CURRENT_TIMESTAMP)`)
	if err := goose.Up(db, "."); err != nil {
		t.Fatal(err)
	}
	var about string
	mustScan(t, db.QueryRow(`SELECT group_concat(id) FROM (SELECT id FROM channel_reports WHERE NOT reporter_confirmed)`), &about)
	if about != "from no" {
		t.Errorf("these are without a confirmed address: %q", about)
	}
	mustExec(t, db, `DELETE FROM channel_reports WHERE id <> 'old'`)
	mustScan(t, db.QueryRow(`SELECT account_id || ' ' || details || ' ' || urgent || ' ' || broadcast_id || message_id FROM channel_reports`), &about)
	if about != "a Look 1 b" {
		t.Errorf("the report is %q", about)
	}

	mustExec(t, db, `INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, created_at, message_id) VALUES ('message', 'c', 'somebody', 'r', 'spam', CURRENT_TIMESTAMP, 'm')`)
	mustExec(t, db, `INSERT INTO channel_reports (id, channel_id, reporter_id, reason, created_at) VALUES ('main', '', 'r', 'spam', CURRENT_TIMESTAMP)`)
	if err := goose.DownTo(db, ".", 13); err != nil {
		t.Fatal(err)
	}
	mustScan(t, db.QueryRow(`SELECT group_concat(id) FROM channel_reports`), &about)
	if about != "old" || columnExists(t, db, "channel_reports", "message_id") {
		t.Errorf("going back left %q", about)
	}
}
