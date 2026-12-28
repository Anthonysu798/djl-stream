-- +goose Up
-- +goose StatementBegin
-- What was known about an account at one moment, for the police, a court or a
-- claimant. Only the operator sees it. There is no foreign key, because it
-- outlives the account.
CREATE TABLE IF NOT EXISTS account_records (
	"id" TEXT NOT NULL PRIMARY KEY,
	"account_id" TEXT NOT NULL,
	"username" TEXT NOT NULL,
	-- safety, copyright or other.
	"kind" TEXT NOT NULL,
	-- What it was made for: suspended, deleted or requested.
	"cause" TEXT NOT NULL,
	"note" TEXT NOT NULL DEFAULT '',
	-- accountrepository.Snapshot as JSON.
	"content" TEXT NOT NULL,
	"created_at" TIMESTAMP NOT NULL,
	-- It is deleted after this.
	"keep_until" TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS account_records_created ON account_records (created_at);
CREATE INDEX IF NOT EXISTS account_records_keep ON account_records (keep_until);
-- +goose StatementEnd
-- +goose StatementBegin
-- What the operator did. Kept for a year.
CREATE TABLE IF NOT EXISTS admin_actions (
	"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
	"created_at" TIMESTAMP NOT NULL,
	"action" TEXT NOT NULL,
	-- A username, or what was blocked.
	"target" TEXT NOT NULL DEFAULT '',
	"note" TEXT NOT NULL DEFAULT '',
	"ip_address" TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS admin_actions_created ON admin_actions (created_at);
-- +goose StatementEnd
-- +goose StatementBegin
-- Who can't sign up or go live. Unlike ip_bans this has nothing to do with chat,
-- it has ranges, and only the operator adds to it.
CREATE TABLE IF NOT EXISTS blocked_sources (
	"id" TEXT NOT NULL PRIMARY KEY,
	-- domain or address.
	"kind" TEXT NOT NULL,
	-- A domain in lower case, or a range such as 203.0.113.0/24.
	"value" TEXT NOT NULL UNIQUE,
	"note" TEXT NOT NULL DEFAULT '',
	"created_at" TIMESTAMP NOT NULL
);
-- +goose StatementEnd
-- +goose StatementBegin
-- Where the stream came from. Only records show it.
ALTER TABLE broadcasts ADD COLUMN ip_address TEXT NOT NULL DEFAULT '';

-- The broadcast that was live, or empty.
ALTER TABLE channel_reports ADD COLUMN broadcast_id TEXT NOT NULL DEFAULT '';
-- Set for reasons that can't wait. These are listed first.
ALTER TABLE channel_reports ADD COLUMN urgent BOOLEAN NOT NULL DEFAULT 0;
UPDATE channel_reports SET urgent = 1 WHERE reason = 'minors';
-- What the operator wrote down when it was handled.
ALTER TABLE channel_reports ADD COLUMN resolution TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE channel_reports DROP COLUMN resolution;
ALTER TABLE channel_reports DROP COLUMN urgent;
ALTER TABLE channel_reports DROP COLUMN broadcast_id;
ALTER TABLE broadcasts DROP COLUMN ip_address;
DROP TABLE IF EXISTS blocked_sources;
DROP TABLE IF EXISTS admin_actions;
DROP TABLE IF EXISTS account_records;
-- +goose StatementEnd
