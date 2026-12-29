-- What the daily job in services/cleanup deletes because nobody uses it. Used by
-- persistence/accountrepository, persistence/userrepository and
-- services/activitypub. Those that delete take a limited number of rows, so that
-- nothing else waits for the database for long.

-- name: DeleteUnusedGuests :many
-- Guests of the server's own chat. The first four conditions are those of the
-- index users_unused_guests. SQLite would take the one for who is blocked, and
-- read and sort nearly everybody each time.
DELETE FROM users WHERE users.id IN (
	SELECT guests.id FROM users AS guests INDEXED BY users_unused_guests
	WHERE guests.authenticated_at IS NULL AND guests.disabled_at IS NULL AND guests.scopes IS NULL AND guests.type = 'STANDARD'
		AND guests.last_used <= @unused_since
		AND (guests.timeout_until IS NULL OR guests.timeout_until <= @now)
		AND NOT EXISTS (SELECT 1 FROM messages WHERE messages.user_id = guests.id)
		AND NOT EXISTS (SELECT 1 FROM auth WHERE auth.user_id = guests.id)
		AND NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.user_id = guests.id)
	ORDER BY guests.last_used LIMIT @max_count
) RETURNING users.id;

-- name: DeleteRetiredUsers :many
-- What is left of deleted accounts, see RetireAccountUser, once the messages they
-- signed are gone as well.
DELETE FROM users WHERE users.id IN (
	SELECT retired.id FROM users AS retired
	WHERE retired.disabled_reason = @disabled_reason AND retired.display_name = @display_name
		AND retired.previous_names = '' AND retired.authenticated_at IS NOT NULL AND retired.disabled_at <= @retired_before
		AND NOT EXISTS (SELECT 1 FROM messages WHERE messages.user_id = retired.id)
		AND NOT EXISTS (SELECT 1 FROM auth WHERE auth.user_id = retired.id)
		AND NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.user_id = retired.id)
	LIMIT @max_count
) RETURNING users.id;

-- name: DeleteTokensOfUsers :exec
DELETE FROM user_access_tokens WHERE user_id IN (sqlc.slice('user_ids'));

-- name: UseGuests :exec
-- Remembers when guests were last there. Nothing needs to know that of others.
UPDATE users SET last_used = @now WHERE id IN (sqlc.slice('user_ids')) AND authenticated_at IS NULL AND type = 'STANDARD';

-- name: GetAccountsToDelete :many
-- Accounts whose address was not confirmed in time. They stay when they ever
-- streamed, are suspended, or somebody may still look into them. With @only_id it
-- says whether that is so for one of them.
SELECT accounts.id FROM accounts JOIN channels ON channels.account_id = accounts.id
WHERE accounts.has_to_confirm = 1 AND accounts.confirm_by <= @now AND accounts.email_verified_at IS NULL AND accounts.suspended_at IS NULL
	AND (CAST(@only_id AS TEXT) = '' OR accounts.id = @only_id)
	AND channels.last_live_at IS NULL
	AND NOT EXISTS (SELECT 1 FROM broadcasts WHERE broadcasts.channel_id = channels.id)
	AND channels.id NOT IN (SELECT channel_reports.channel_id FROM channel_reports)
	AND accounts.id NOT IN (SELECT channel_reports.reporter_id FROM channel_reports)
	AND accounts.id NOT IN (SELECT account_records.account_id FROM account_records)
ORDER BY accounts.confirm_by LIMIT @max_count;

-- name: KeepUnconfirmedAccounts :execrows
-- For a site that can't send emails anymore, where nobody can confirm anything.
UPDATE accounts SET has_to_confirm = 0, confirm_by = NULL WHERE id IN (
	SELECT waiting.id FROM accounts AS waiting WHERE waiting.has_to_confirm = 1 LIMIT @max_count
);

-- name: DeleteFailedDeliveries :execrows
-- These were given up and are never tried again.
DELETE FROM ap_delivery_queue WHERE ap_delivery_queue.id IN (
	SELECT failed.id FROM ap_delivery_queue AS failed
	WHERE failed.failed_at IS NOT NULL AND julianday(failed.failed_at) <= julianday(@failed_before) LIMIT @max_count
);
