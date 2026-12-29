-- What the daily job in services/cleanup deletes because nobody uses it. Used by
-- persistence/accountrepository, persistence/userrepository and
-- services/activitypub. Those that delete take a limited number of rows, so that
-- nothing else waits for the database for long.
--
-- confirm_by, confirm_since and used_at are seconds of site_clock, which
-- only counts while the server is on. See the migration 00016.

-- name: AdvanceSiteClock :one
-- Adds what the server counted, but not more than went by since the last time. So two
-- servers together don't add more than one. The time of day can only make it less, and
-- only once after it was set back, because looked_at follows it then. It stays up to
-- two seconds behind, as both numbers are rounded.
UPDATE site_clock SET
	seconds = seconds + max(0, min(CAST(@by_seconds AS INTEGER), COALESCE(CAST(@now AS INTEGER) - looked_at, CAST(@by_seconds AS INTEGER)))),
	looked_at = CASE WHEN looked_at <= CAST(@now AS INTEGER)
		THEN max(looked_at + min(CAST(@by_seconds AS INTEGER), CAST(@now AS INTEGER) - looked_at), CAST(@now AS INTEGER) - 2)
		ELSE CAST(@now AS INTEGER) END
RETURNING seconds, cleaned_at;

-- The four after this take the clock back, when it can't be right. What was stored
-- with it in the meantime comes along, so that all of the time is given again.

-- name: SetSiteClockBack :exec
UPDATE site_clock SET seconds = @seconds WHERE seconds > @seconds;

-- name: SetGuestsBack :exec
UPDATE users SET used_at = CAST(@seconds AS INTEGER) WHERE used_at > CAST(@seconds AS INTEGER);

-- name: ForgetImpossibleWaiting :exec
UPDATE accounts SET confirm_waited = 0, confirm_since = NULL, confirm_by = NULL WHERE confirm_waited > CAST(@seconds AS INTEGER);

-- name: SetTimeToConfirmBack :exec
UPDATE accounts SET confirm_by = CAST(@seconds AS INTEGER) + confirm_by - confirm_since, confirm_since = CAST(@seconds AS INTEGER)
WHERE confirm_since > CAST(@seconds AS INTEGER);

-- name: RestoreSiteClock :exec
-- Nothing was stored with a later time than the clock had.
INSERT INTO site_clock (id, seconds, cleaned_at) SELECT 1, latest, latest FROM (SELECT max(
	(SELECT COALESCE(max(used_at), 0) FROM users),
	(SELECT COALESCE(max(confirm_since), 0) FROM accounts)
) AS latest);

-- name: SetSiteCleaned :exec
UPDATE site_clock SET cleaned_at = seconds;

-- name: GetSiteTime :one
SELECT seconds FROM site_clock;

-- name: GetUnusedGuests :many
-- Guests of the server's own chat. The first four conditions are those of the
-- index users_unused_guests. SQLite would take the one for who is blocked, and
-- read and sort nearly everybody each time.
SELECT guests.id FROM users AS guests INDEXED BY users_unused_guests
WHERE guests.authenticated_at IS NULL AND guests.disabled_at IS NULL AND guests.scopes IS NULL AND guests.type = 'STANDARD'
	AND guests.used_at <= @unused_since
	AND (guests.timeout_until IS NULL OR guests.timeout_until <= @now)
	AND NOT EXISTS (SELECT 1 FROM messages WHERE messages.user_id = guests.id)
	AND NOT EXISTS (SELECT 1 FROM auth WHERE auth.user_id = guests.id)
	AND NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.user_id = guests.id)
ORDER BY guests.used_at LIMIT @max_count;

-- name: GetRetiredUsers :many
-- What is left of deleted accounts, see RetireAccountUser, once the messages they
-- signed are gone as well.
SELECT retired.id FROM users AS retired
WHERE retired.disabled_reason = @disabled_reason AND retired.display_name = @display_name
	AND retired.previous_names = '' AND retired.authenticated_at IS NOT NULL AND retired.disabled_at <= @retired_before
	AND NOT EXISTS (SELECT 1 FROM messages WHERE messages.user_id = retired.id)
	AND NOT EXISTS (SELECT 1 FROM auth WHERE auth.user_id = retired.id)
	AND NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.user_id = retired.id)
LIMIT @max_count;

-- name: DeleteTokensOfUsers :exec
DELETE FROM user_access_tokens WHERE user_id IN (sqlc.slice('user_ids'));

-- name: DeleteUsersByID :execrows
-- After what refers to them. None of them has an identity in auth.
DELETE FROM users WHERE id IN (sqlc.slice('user_ids'));

-- name: UseGuests :exec
-- Remembers when guests were last there. Nothing needs to know that of others.
UPDATE users SET used_at = (SELECT seconds FROM site_clock) WHERE users.id IN (sqlc.slice('user_ids')) AND authenticated_at IS NULL AND type = 'STANDARD';

-- name: CountGuestsFromNow :execrows
-- For guests of whom nobody knows when they were last there.
UPDATE users SET used_at = (SELECT seconds FROM site_clock) WHERE users.id IN (
	SELECT guests.id FROM users AS guests INDEXED BY users_unused_guests
	WHERE guests.authenticated_at IS NULL AND guests.disabled_at IS NULL AND guests.scopes IS NULL AND guests.type = 'STANDARD'
		AND guests.used_at IS NULL
	LIMIT @max_count
);

-- name: GetAccountsToDelete :many
-- Accounts whose address was not confirmed in time. They stay when they ever
-- streamed, are suspended, moderate a channel, or somebody may still look into them.
-- With @only_id it says whether that is so for one of them.
--
-- Every table with the id of an account has to be thought of here: either its rows
-- keep the account, or they go with it in Repository.Delete. A test in
-- persistence/accountrepository fails for a table that it does not know.
SELECT accounts.id FROM accounts
JOIN channels ON channels.account_id = accounts.id
JOIN users ON users.id = accounts.user_id
WHERE accounts.has_to_confirm = 1 AND accounts.confirm_by <= @now AND accounts.email_verified_at IS NULL AND accounts.suspended_at IS NULL
	AND (CAST(@only_id AS TEXT) = '' OR accounts.id = @only_id)
	AND channels.last_live_at IS NULL
	AND COALESCE(users.scopes, '') = ''
	AND accounts.id NOT IN (SELECT channel_moderators.account_id FROM channel_moderators)
	AND NOT EXISTS (SELECT 1 FROM broadcasts WHERE broadcasts.channel_id = channels.id)
	AND channels.id NOT IN (SELECT channel_reports.channel_id FROM channel_reports)
	AND accounts.id NOT IN (SELECT channel_reports.account_id FROM channel_reports)
	AND accounts.id NOT IN (SELECT channel_reports.reporter_id FROM channel_reports)
	AND accounts.id NOT IN (SELECT account_records.account_id FROM account_records)
	AND accounts.id NOT IN (SELECT copyright_notices.account_id FROM copyright_notices)
ORDER BY accounts.confirm_by LIMIT @max_count;

-- name: KeepUnconfirmedAccounts :execrows
-- For a site that can't send emails anymore, where nobody can confirm anything.
UPDATE accounts SET has_to_confirm = 0, confirm_since = NULL, confirm_by = NULL WHERE id IN (
	SELECT waiting.id FROM accounts AS waiting WHERE waiting.has_to_confirm = 1 LIMIT @max_count
);

-- name: DeleteFailedDeliveries :execrows
-- These were given up and are never tried again.
DELETE FROM ap_delivery_queue WHERE ap_delivery_queue.id IN (
	SELECT failed.id FROM ap_delivery_queue AS failed
	WHERE failed.failed_at IS NOT NULL AND julianday(failed.failed_at) <= julianday(@failed_before) LIMIT @max_count
);
