-- +goose Up
-- +goose StatementBegin
-- Notices of claimed infringement, which Canadian law makes the operator pass on
-- to the owner of the channel. Only the operator sees them.
CREATE TABLE IF NOT EXISTS copyright_notices (
	"id" TEXT NOT NULL PRIMARY KEY,
	-- What the claimant calls it by. It can't be guessed.
	"reference" TEXT NOT NULL UNIQUE,
	-- form, or email for one that the operator entered.
	"source" TEXT NOT NULL,
	"received_at" TIMESTAMP NOT NULL,
	"claimant" TEXT NOT NULL,
	-- Empty for one that came by post.
	"claimant_email" TEXT NOT NULL DEFAULT '',
	-- The handle at the time it was received.
	"channel" TEXT NOT NULL,
	-- Whose channel it was then. Somebody else can get the handle later. Empty for
	-- the server's own channel and when there was none. There is no foreign key,
	-- because the notice outlives the account.
	"account_id" TEXT NOT NULL DEFAULT '',
	-- When the work was used. NULL when only the text says so.
	"happened_at" TIMESTAMP,
	-- The whole notice as it is passed on.
	"content" TEXT NOT NULL,
	-- new, forwarded or refused.
	"state" TEXT NOT NULL DEFAULT 'new',
	"handled_at" TIMESTAMP,
	-- Why it was not forwarded.
	"reason" TEXT NOT NULL DEFAULT '',
	-- Whether the claimant has to hear what became of it, and when that was.
	"tell_claimant" BOOLEAN NOT NULL DEFAULT 1,
	"told_at" TIMESTAMP,
	-- When the operator heard that the claimant went to court.
	"court_at" TIMESTAMP,
	-- The record of whose channel it was, in account_records, or empty.
	"record_id" TEXT NOT NULL DEFAULT '',
	-- It is deleted after this, once it is not new anymore.
	"keep_until" TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS copyright_notices_received ON copyright_notices (received_at);
CREATE INDEX IF NOT EXISTS copyright_notices_account ON copyright_notices (account_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS copyright_notices;
-- +goose StatementEnd
