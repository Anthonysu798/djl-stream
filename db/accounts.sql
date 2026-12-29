-- Accounts, sessions and codes. Used by persistence/accountrepository.

-- name: GetAccountByID :one
SELECT * FROM accounts WHERE id = ?;

-- name: GetAccountByUserID :one
SELECT * FROM accounts WHERE user_id = ?;

-- name: GetAccountByUsernameKey :one
SELECT * FROM accounts WHERE username_key = ?;

-- name: GetAccountByEmailKey :one
SELECT * FROM accounts WHERE email_key = ?;

-- name: CountChatUsersNamed :one
-- Names that somebody in the chat of the server itself has proven to be theirs.
SELECT count(*) FROM users WHERE lower(display_name) = @name_key AND (type = 'API' OR authenticated_at IS NOT NULL) AND disabled_at IS NULL;

-- name: CreateAccountUser :exec
INSERT INTO users(id, display_name, display_color, previous_names, created_at, authenticated_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: CreateAccount :exec
INSERT INTO accounts(id, user_id, username, username_key, email, email_key, password_hash, language, created_at, has_to_confirm) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateAccountChannel :exec
INSERT INTO channels(id, account_id, stream_key, stream_key_hash, chat_settings, created_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: CreateAccountLevel :exec
INSERT INTO account_levels(account_id) VALUES (?);

-- name: GetAccountChannelID :one
SELECT id FROM channels WHERE account_id = ?;

-- name: SetAccountPassword :exec
UPDATE accounts SET password_hash = ? WHERE id = ?;

-- name: SetAccountEmail :exec
-- Once an address was confirmed, the account stays also when the next one is not.
-- Nobody got a code at another address yet, so the time to confirm it starts anew,
-- and what went by until now is added up.
UPDATE accounts SET email = @email, email_key = @email_key, email_verified_at = @email_verified_at,
	has_to_confirm = CASE WHEN @email_verified_at IS NULL THEN has_to_confirm ELSE 0 END,
	confirm_waited = confirm_waited + COALESCE((SELECT seconds FROM site_clock) - confirm_since, 0), confirm_since = NULL, confirm_by = NULL
WHERE accounts.id = @id;

-- name: SetAccountEmailVerified :exec
UPDATE accounts SET email_verified_at = ?, has_to_confirm = 0, confirm_since = NULL, confirm_by = NULL WHERE id = ? AND email_verified_at IS NULL;

-- name: StartTimeToConfirm :exec
-- Only the first time, and not when the address is another one by now.
UPDATE accounts SET confirm_since = (SELECT seconds FROM site_clock),
	confirm_by = (SELECT seconds FROM site_clock) + max(0, min(CAST(@within AS INTEGER), CAST(@altogether AS INTEGER) - confirm_waited))
WHERE accounts.id = @id AND email = @email AND has_to_confirm = 1 AND confirm_by IS NULL;

-- name: RestartTimeToConfirm :exec
-- For an account that was suspended. Nobody could confirm anything then, so that time
-- does not count, and the next code starts it anew.
UPDATE accounts SET confirm_since = NULL, confirm_by = NULL WHERE id = ?;

-- name: StopTimeToConfirm :exec
-- What went by with a code is still added up, or somebody could go on forever.
UPDATE accounts SET confirm_waited = confirm_waited + COALESCE((SELECT seconds FROM site_clock) - confirm_since, 0),
	confirm_since = NULL, confirm_by = NULL
WHERE accounts.id = @id AND email = @email;

-- name: SetAccountProfile :exec
UPDATE accounts SET bio = ?, links = ? WHERE id = ?;

-- name: SetAccountLanguage :exec
UPDATE accounts SET language = ? WHERE id = ?;

-- name: SetAccountTheme :exec
UPDATE accounts SET theme = ? WHERE id = ?;

-- name: SetAccountAvatar :exec
UPDATE accounts SET avatar = ? WHERE id = ?;

-- name: SetAccountBanner :exec
UPDATE accounts SET banner = ? WHERE id = ?;

-- name: SetAccountSuspension :execrows
UPDATE accounts SET suspended_at = ?, suspended_reason = ? WHERE id = ?;

-- name: DisableSuspendedUser :exec
-- Hides what somebody wrote in any chat. Whoever is blocked already stays so.
UPDATE users SET disabled_at = ?, disabled_reason = ? WHERE id = ? AND disabled_at IS NULL;

-- name: EnableRestoredUser :exec
-- Only takes back what DisableSuspendedUser did.
UPDATE users SET disabled_at = NULL, disabled_reason = NULL
WHERE id = (SELECT user_id FROM accounts WHERE accounts.id = @account_id) AND disabled_reason = @disabled_reason;

-- name: CountChatTokensOf :one
-- Signing in to the server's own chat in another way gives a token to somebody
-- else.
SELECT count(*) FROM user_access_tokens WHERE token = ? AND user_id = ?;

-- name: SetAccountSessionChatToken :exec
UPDATE account_sessions SET chat_token = ? WHERE id = ?;

-- name: DeleteChatToken :exec
DELETE FROM user_access_tokens WHERE token = ?;

-- name: CreateAccountSession :exec
INSERT INTO account_sessions(id, token_hash, account_id, chat_token, created_at, last_seen_at, expires_at, user_agent, ip_address) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetAccountSessionByToken :one
SELECT sqlc.embed(account_sessions), sqlc.embed(accounts) FROM account_sessions JOIN accounts ON accounts.id = account_sessions.account_id WHERE account_sessions.token_hash = ?;

-- name: TouchAccountSession :exec
UPDATE account_sessions SET last_seen_at = ?, expires_at = ?, ip_address = ? WHERE id = ?;

-- name: GetAccountSessions :many
SELECT * FROM account_sessions WHERE account_id = ? AND expires_at > ? ORDER BY last_seen_at DESC;

-- The queries that end sessions return the chat tokens, which end with them.

-- name: DeleteAccountSession :many
DELETE FROM account_sessions WHERE id = ? AND account_id = ? RETURNING chat_token;

-- name: DeleteAccountSessionByToken :many
DELETE FROM account_sessions WHERE token_hash = ? RETURNING chat_token;

-- name: DeleteOtherAccountSessions :many
-- Without a session to keep, which is the empty id, it deletes all of them.
DELETE FROM account_sessions WHERE account_id = @account_id AND id <> @keep_id RETURNING chat_token;

-- name: TrimAccountSessions :many
-- Forgets the browsers that were quiet for longest once there are too many.
DELETE FROM account_sessions WHERE account_sessions.account_id = @account_id AND id NOT IN (
	SELECT recent.id FROM account_sessions AS recent WHERE recent.account_id = @account_id ORDER BY recent.last_seen_at DESC LIMIT @keep
) RETURNING chat_token;

-- name: DeleteExpiredAccountSessions :many
DELETE FROM account_sessions WHERE expires_at <= ? RETURNING chat_token;

-- name: SaveAccountCode :exec
-- Replaces the code there is.
INSERT INTO account_codes(account_id, purpose, code_hash, email, attempts, created_at, expires_at)
VALUES (@account_id, @purpose, @code_hash, @email, 0, @created_at, @expires_at)
ON CONFLICT(account_id, purpose) DO UPDATE SET
	code_hash = excluded.code_hash, email = excluded.email, attempts = 0,
	created_at = excluded.created_at, expires_at = excluded.expires_at;

-- name: GetAccountCode :one
SELECT * FROM account_codes WHERE account_id = ? AND purpose = ?;

-- name: CountAccountCodeAttempt :execrows
UPDATE account_codes SET attempts = attempts + 1 WHERE account_id = @account_id AND purpose = @purpose AND code_hash = @code_hash AND attempts < @max_attempts;

-- name: DeleteAccountCode :execrows
DELETE FROM account_codes WHERE account_id = ? AND purpose = ?;

-- name: DeleteAccountCodes :exec
DELETE FROM account_codes WHERE account_id = ?;

-- name: DeleteExpiredAccountCodes :exec
DELETE FROM account_codes WHERE expires_at <= ?;

-- name: GetAccountsPage :many
-- For the admin, the newest first. @search is in lower case and is looked for
-- in usernames and email addresses. With @only_suspended the others are left out.
SELECT sqlc.embed(accounts), channels.id AS channel_id,
	(SELECT count(*) FROM channel_follows WHERE channel_follows.channel_id = channels.id) AS follower_count
FROM accounts JOIN channels ON channels.account_id = accounts.id
WHERE (CAST(@search AS TEXT) = '' OR instr(accounts.username_key, @search) > 0 OR instr(accounts.email_key, @search) > 0)
	AND (CAST(@only_suspended AS INTEGER) = 0 OR accounts.suspended_at IS NOT NULL)
ORDER BY accounts.created_at DESC, accounts.id
LIMIT @page_limit OFFSET @page_offset;

-- name: CountAccounts :one
-- How many accounts GetAccountsPage has on all pages together.
SELECT count(*) FROM accounts
WHERE (CAST(@search AS TEXT) = '' OR instr(accounts.username_key, @search) > 0 OR instr(accounts.email_key, @search) > 0)
	AND (CAST(@only_suspended AS INTEGER) = 0 OR accounts.suspended_at IS NOT NULL);

-- name: GetAccountsOfChannels :many
-- The accounts of the channels that are live, for the admin.
SELECT sqlc.embed(accounts), channels.id AS channel_id,
	(SELECT count(*) FROM channel_follows WHERE channel_follows.channel_id = channels.id) AS follower_count
FROM accounts JOIN channels ON channels.account_id = accounts.id
WHERE channels.id IN (sqlc.slice('channel_ids'))
ORDER BY accounts.created_at DESC, accounts.id;

-- name: GetLastSeenOfAccounts :many
SELECT account_id, last_seen_at FROM account_sessions WHERE account_id IN (sqlc.slice('account_ids'));

-- name: DeleteChannelReports :exec
-- What an account reported and nobody has handled stays, see
-- ForgetAccountAsReporter. So does what others wrote in its chat and was
-- reported, because that is about them.
DELETE FROM channel_reports WHERE account_id = @account_id OR (reporter_id = @account_id AND resolved_at IS NOT NULL);

-- name: ForgetAccountAsReporter :exec
UPDATE channel_reports SET reporter_id = '' WHERE reporter_id = ?;

-- name: DeleteChannelBroadcasts :exec
DELETE FROM broadcasts WHERE channel_id = ?;

-- name: DeleteAccountBans :exec
DELETE FROM channel_bans WHERE channel_id = @channel_id OR account_id = @account_id;

-- name: ForgetAccountAsBanner :exec
UPDATE channel_bans SET created_by = '' WHERE created_by = ?;

-- name: DeleteAccountModerators :exec
DELETE FROM channel_moderators WHERE channel_id = @channel_id OR account_id = @account_id;

-- name: DeleteAccountFollows :exec
DELETE FROM channel_follows WHERE channel_id = @channel_id OR account_id = @account_id;

-- name: DeleteMessagesOfChannel :exec
-- The empty channel is the server's own, which has no account.
DELETE FROM messages WHERE channel_id = ? AND channel_id <> '';

-- name: DeleteAccountChannel :exec
DELETE FROM channels WHERE account_id = ?;

-- name: DeleteAccountXPDays :exec
DELETE FROM account_xp_days WHERE account_id = ?;

-- name: DeleteAccountLevel :exec
DELETE FROM account_levels WHERE account_id = ?;

-- name: DeleteAccount :execrows
DELETE FROM accounts WHERE id = ?;

-- name: RetireAccountUser :exec
-- Messages in other channels keep their author, who has no name anymore.
UPDATE users SET display_name = ?, previous_names = '', namechanged_at = NULL, scopes = NULL, timeout_until = NULL, disabled_at = ?, disabled_reason = ? WHERE id = ?;

-- name: ClearAccountProfile :exec
UPDATE accounts SET bio = '', links = '[]', avatar = '', banner = '' WHERE id = ?;

-- name: ResetAccountUserName :exec
-- The name in the chat of the server's own channel, which people can choose.
UPDATE users SET display_name = (SELECT username FROM accounts WHERE accounts.user_id = users.id), previous_names = '', namechanged_at = NULL
WHERE id = (SELECT user_id FROM accounts WHERE accounts.id = ?);

-- name: GetSuspendedPictures :many
SELECT avatar, banner FROM accounts WHERE suspended_at IS NOT NULL AND (avatar <> '' OR banner <> '');

-- name: GetAccountsOfUsers :many
-- The usernames, which unlike the names in the chat are nobody else's.
SELECT user_id, id, username FROM accounts WHERE user_id IN (sqlc.slice('user_ids'));
