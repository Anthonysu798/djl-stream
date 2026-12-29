-- +goose Up
-- +goose StatementBegin

-- What the daily job in services/cleanup needs to delete what nobody uses.

-- Set for accounts that signed up while the site had a mail server, until an
-- address was confirmed. Those from before this version stay for good.
ALTER TABLE accounts ADD COLUMN has_to_confirm BOOLEAN NOT NULL DEFAULT 0;
-- Until when such an account has to confirm its address, or it is deleted. The time
-- starts when the mail server has taken an email with a code, and is empty before.
ALTER TABLE accounts ADD COLUMN confirm_by TIMESTAMP;
CREATE INDEX IF NOT EXISTS accounts_to_confirm ON accounts (confirm_by) WHERE has_to_confirm = 1;

-- Until now last_used only changed for bots, so for guests of the server's own
-- chat it is when they came first. Nobody knows when they were last there, so
-- their time starts today.
UPDATE users SET last_used = CURRENT_TIMESTAMP WHERE authenticated_at IS NULL AND type IS NOT 'API';

-- The conditions are those of DeleteUnusedGuests in db/cleanup.sql, which only
-- uses the index when it has all of them.
CREATE INDEX IF NOT EXISTS users_unused_guests ON users (last_used)
WHERE authenticated_at IS NULL AND disabled_at IS NULL AND scopes IS NULL AND type = 'STANDARD';

-- For DeleteRetiredUsers. Few people are blocked, and most of these are what is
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
ALTER TABLE accounts DROP COLUMN confirm_by;
ALTER TABLE accounts DROP COLUMN has_to_confirm;
-- +goose StatementEnd
