-- +goose Up
-- +goose StatementBegin
-- Reports can also be about a chat message, or about the server's own channel,
-- which has no row in channels. Made again rather than changed, because SQLite
-- can't take a foreign key away.
CREATE TABLE channel_reports_new (
	"id" TEXT NOT NULL PRIMARY KEY,
	-- Where it was. Empty is the server's own channel. A report about a message
	-- outlives the channel.
	"channel_id" TEXT NOT NULL,
	-- Whom it is about: the owner of the channel, or the author of the message.
	-- Empty for the server's own channel, and for a message whose author had deleted
	-- their account before the report.
	"account_id" TEXT NOT NULL DEFAULT '',
	-- An account, or empty once it was deleted.
	"reporter_id" TEXT NOT NULL,
	"reason" TEXT NOT NULL,
	"details" TEXT NOT NULL DEFAULT '',
	"created_at" TIMESTAMP NOT NULL,
	"resolved_at" TIMESTAMP,
	-- The broadcast that was live, or empty.
	"broadcast_id" TEXT NOT NULL DEFAULT '',
	-- Set for reasons that can't wait. These are listed first.
	"urgent" BOOLEAN NOT NULL DEFAULT 0,
	-- What the operator wrote down when it was handled.
	"resolution" TEXT NOT NULL DEFAULT '',
	-- The message, or empty when it is about the channel. The rest is a copy of it,
	-- because messages are deleted after about two hours.
	"message_id" TEXT NOT NULL DEFAULT '',
	-- HTML, as in messages.
	"message_body" TEXT NOT NULL DEFAULT '',
	"message_at" TIMESTAMP,
	-- Whether it was hidden before the report. Then the reporter may never have
	-- seen it.
	"message_hidden" BOOLEAN NOT NULL DEFAULT 0,
	-- Whether the reporter had a confirmed address then, or nobody needed one. These
	-- are listed first, as it is easy to make many accounts without.
	"reporter_confirmed" BOOLEAN NOT NULL DEFAULT 0
);
INSERT INTO channel_reports_new (id, channel_id, account_id, reporter_id, reason, details, created_at, resolved_at, broadcast_id, urgent, resolution, reporter_confirmed)
SELECT id, channel_id, COALESCE((SELECT account_id FROM channels WHERE channels.id = channel_id), ''),
	reporter_id, reason, details, created_at, resolved_at, broadcast_id, urgent, resolution,
	-- Nobody has confirmed an address where the server can't send email. Of a reporter
	-- who is gone it is not known, and they get the benefit of the doubt.
	NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.id = reporter_id AND accounts.email_verified_at IS NULL)
		OR NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.email_verified_at IS NOT NULL)
FROM channel_reports;
DROP TABLE channel_reports;
ALTER TABLE channel_reports_new RENAME TO channel_reports;
-- The open ones in the order of the operator's list, which there can be many of.
CREATE INDEX IF NOT EXISTS channel_reports_open ON channel_reports (urgent DESC, reporter_confirmed DESC, created_at, id) WHERE resolved_at IS NULL;
CREATE INDEX IF NOT EXISTS channel_reports_reporter ON channel_reports (reporter_id, resolved_at);
CREATE INDEX IF NOT EXISTS channel_reports_account ON channel_reports (account_id, resolved_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Without the message, a report would look like one about the owner of the channel.
DELETE FROM channel_reports WHERE message_id <> '' OR channel_id = '';
DROP INDEX IF EXISTS channel_reports_account;
DROP INDEX IF EXISTS channel_reports_reporter;
DROP INDEX IF EXISTS channel_reports_open;
CREATE INDEX IF NOT EXISTS channel_reports_open ON channel_reports (resolved_at, created_at);
ALTER TABLE channel_reports DROP COLUMN reporter_confirmed;
ALTER TABLE channel_reports DROP COLUMN message_hidden;
ALTER TABLE channel_reports DROP COLUMN message_at;
ALTER TABLE channel_reports DROP COLUMN message_body;
ALTER TABLE channel_reports DROP COLUMN message_id;
ALTER TABLE channel_reports DROP COLUMN account_id;
-- +goose StatementEnd
