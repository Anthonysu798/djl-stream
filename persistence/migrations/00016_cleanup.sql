-- +goose Up
-- +goose StatementBegin

-- What the daily job in services/cleanup needs to delete what nobody uses.

-- For how many seconds the site has been on, all runs of the server together. The
-- times below are in it, because people can only come back or confirm something while
-- the site is there, and a wrong clock must not take that time from them.
CREATE TABLE IF NOT EXISTS site_clock (
	"id" INTEGER NOT NULL PRIMARY KEY CHECK (id = 1),
	-- At most about 95 years, as Go counts in nanoseconds.
	"seconds" INTEGER NOT NULL CHECK (typeof(seconds) = 'integer' AND seconds BETWEEN 0 AND 3000000000),
	-- The time of day when something was last added, in Unix seconds. No more is added
	-- than went by since then, also when two servers use the database.
	"looked_at" INTEGER CHECK (typeof(looked_at) IN ('integer', 'null')),
	-- What the clock said when the daily job last ran.
	"cleaned_at" INTEGER CHECK (typeof(cleaned_at) IN ('integer', 'null') AND cleaned_at BETWEEN 0 AND seconds)
);
INSERT OR IGNORE INTO site_clock (id, seconds) VALUES (1, 0);

-- Set for accounts that signed up while the site had a mail server, until an
-- address was confirmed. Those from before this version stay for good.
ALTER TABLE accounts ADD COLUMN has_to_confirm BOOLEAN NOT NULL DEFAULT 0;
-- When the mail server took the first email with a code for the address, and until
-- when it has to be confirmed, or the account is deleted. Empty before that.
ALTER TABLE accounts ADD COLUMN confirm_since INTEGER;
ALTER TABLE accounts ADD COLUMN confirm_by INTEGER;
-- How long the account had codes for addresses that were replaced. All of it together
-- has an end.
ALTER TABLE accounts ADD COLUMN confirm_waited INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS accounts_to_confirm ON accounts (confirm_by) WHERE has_to_confirm = 1;

-- When a guest of the server's own chat was last there. The job fills it in where it
-- is empty, so the time of guests from before this version starts then.
ALTER TABLE users ADD COLUMN used_at INTEGER;

-- The conditions are those of GetUnusedGuests in db/cleanup.sql, which only
-- uses the index when it has all of them.
CREATE INDEX IF NOT EXISTS users_unused_guests ON users (used_at)
WHERE authenticated_at IS NULL AND disabled_at IS NULL AND scopes IS NULL AND type = 'STANDARD';

-- For GetRetiredUsers. Few people are blocked, and most of these are what is
-- left of deleted accounts.
CREATE INDEX IF NOT EXISTS users_retired ON users (disabled_reason) WHERE disabled_reason IS NOT NULL;

-- Without these, deleting a guest reads all tokens and identities.
CREATE INDEX IF NOT EXISTS user_access_tokens_user ON user_access_tokens (user_id);
CREATE INDEX IF NOT EXISTS auth_user ON auth (user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS auth_user;
DROP INDEX IF EXISTS user_access_tokens_user;
DROP INDEX IF EXISTS users_retired;
DROP INDEX IF EXISTS users_unused_guests;
DROP INDEX IF EXISTS accounts_to_confirm;
ALTER TABLE users DROP COLUMN used_at;
ALTER TABLE accounts DROP COLUMN confirm_waited;
ALTER TABLE accounts DROP COLUMN confirm_by;
ALTER TABLE accounts DROP COLUMN confirm_since;
ALTER TABLE accounts DROP COLUMN has_to_confirm;
DROP TABLE IF EXISTS site_clock;
-- +goose StatementEnd
