-- +goose Up
-- +goose StatementBegin
-- Emails of the operator to everybody with an account.
CREATE TABLE IF NOT EXISTS announcements (
	"id" TEXT NOT NULL PRIMARY KEY,
	"subject" TEXT NOT NULL,
	"body" TEXT NOT NULL,
	"include_suspended" BOOLEAN NOT NULL DEFAULT 0,
	"per_hour" INTEGER NOT NULL,
	-- "sending", "stopped" or "done". At most one is being sent.
	"state" TEXT NOT NULL,
	-- Why it stopped by itself.
	"problem" TEXT NOT NULL DEFAULT '',
	"created_at" TIMESTAMP NOT NULL,
	-- When the latest email was sent, which the next one waits for even after a
	-- restart.
	"last_attempt_at" TIMESTAMP,
	"finished_at" TIMESTAMP
);
-- +goose StatementEnd
-- +goose StatementBegin
-- Who gets one. The address is not here: it is the one that the account has when
-- its turn comes.
CREATE TABLE IF NOT EXISTS announcement_recipients (
	"announcement_id" TEXT NOT NULL,
	"account_id" TEXT NOT NULL,
	-- "waiting", "sending", "sent", "failed", or "unsure" for one that may have
	-- arrived. Only "waiting" and "failed" are ever tried again.
	"state" TEXT NOT NULL DEFAULT 'waiting',
	"problem" TEXT NOT NULL DEFAULT '',
	"changed_at" TIMESTAMP NOT NULL,
	PRIMARY KEY (announcement_id, account_id),
	FOREIGN KEY(announcement_id) REFERENCES announcements(id),
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
CREATE INDEX IF NOT EXISTS announcement_recipients_state ON announcement_recipients (announcement_id, state);
CREATE INDEX IF NOT EXISTS announcement_recipients_account ON announcement_recipients (account_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS announcement_recipients;
DROP TABLE IF EXISTS announcements;
-- +goose StatementEnd
