-- Records of accounts, what the operator did and who is blocked. Used by
-- persistence/accountrepository and persistence/safetyrepository.

-- name: AddAccountRecord :exec
INSERT INTO account_records (id, account_id, username, kind, cause, note, content, created_at, keep_until) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetAccountRecords :many
-- Without the content, which can be large.
SELECT id, account_id, username, kind, cause, note, created_at, keep_until,
	CAST(EXISTS (SELECT 1 FROM accounts WHERE accounts.id = account_records.account_id) AS INTEGER) AS has_account
FROM account_records ORDER BY created_at DESC, id LIMIT ? OFFSET ?;

-- name: CountAccountRecords :one
SELECT count(*) FROM account_records;

-- name: GetAccountRecord :one
SELECT * FROM account_records WHERE id = ?;

-- name: SetAccountRecordKeepUntil :exec
UPDATE account_records SET keep_until = ? WHERE id = ?;

-- name: DeleteAccountRecord :exec
DELETE FROM account_records WHERE id = ?;

-- name: DeleteExpiredAccountRecords :execrows
DELETE FROM account_records WHERE keep_until <= ?;

-- name: CountOpenReportsAboutAccount :one
SELECT count(*) FROM channel_reports WHERE account_id = ? AND resolved_at IS NULL;

-- The four after this are what a record holds next to the account itself.

-- name: GetRecordSessions :many
SELECT created_at, last_seen_at, user_agent, ip_address FROM account_sessions WHERE account_id = ? ORDER BY last_seen_at DESC;

-- name: GetRecordBroadcasts :many
SELECT sqlc.embed(broadcasts), COALESCE(categories.name, '') AS category_name
FROM broadcasts LEFT JOIN categories ON categories.id = broadcasts.category_id
WHERE broadcasts.channel_id = ? ORDER BY broadcasts.started_at DESC LIMIT ?;

-- name: GetRecordReports :many
-- About the channel of the account, and about what it wrote anywhere. The handle
-- is empty for the server's own chat, and once the channel is gone.
SELECT sqlc.embed(channel_reports), COALESCE(accounts.username, '') AS reporter, COALESCE(owners.username, '') AS handle
FROM channel_reports
LEFT JOIN accounts ON accounts.id = channel_reports.reporter_id
LEFT JOIN channels ON channels.id = channel_reports.channel_id
LEFT JOIN accounts AS owners ON owners.id = channels.account_id
WHERE channel_reports.account_id = ? ORDER BY channel_reports.created_at DESC LIMIT ?;

-- name: GetRecordMessages :many
-- What was written in the channel, and by its owner anywhere. The handle is
-- empty for the server's own chat. People choose the name that the chat shows, and
-- it can be the username of somebody else.
SELECT messages.id, COALESCE(messages.body, '') AS body, messages.timestamp, messages.hidden_at,
	COALESCE(messages.user_id, '') AS user_id, COALESCE(users.display_name, '') AS author,
	COALESCE(authors.username, '') AS author_username, COALESCE(owners.username, '') AS handle
FROM messages
LEFT JOIN users ON users.id = messages.user_id
LEFT JOIN accounts AS authors ON authors.user_id = messages.user_id
LEFT JOIN channels ON channels.id = messages.channel_id
LEFT JOIN accounts AS owners ON owners.id = channels.account_id
WHERE messages.channel_id = @channel_id OR messages.user_id = @user_id
ORDER BY messages.timestamp DESC LIMIT @max_count;

-- name: AddAdminAction :exec
INSERT INTO admin_actions (created_at, action, target, note, ip_address) VALUES (?, ?, ?, ?, ?);

-- name: GetAdminActions :many
SELECT * FROM admin_actions ORDER BY id DESC LIMIT ? OFFSET ?;

-- name: CountAdminActions :one
SELECT count(*) FROM admin_actions;

-- name: DeleteOldAdminActions :exec
DELETE FROM admin_actions WHERE created_at <= ?;

-- name: DeleteOldChannelReports :exec
-- Those that were handled before a time.
DELETE FROM channel_reports WHERE resolved_at <= ?;

-- name: ClearOldBroadcastAddresses :exec
UPDATE broadcasts SET ip_address = '' WHERE ended_at <= ? AND ip_address <> '';

-- name: AddBlockedSource :execrows
INSERT INTO blocked_sources (id, kind, value, note, created_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT (value) DO NOTHING;

-- name: GetBlockedSources :many
SELECT * FROM blocked_sources ORDER BY created_at DESC, value;

-- name: GetBlockedValues :many
SELECT value FROM blocked_sources WHERE kind = ?;

-- name: CountBlockedSources :one
SELECT count(*) FROM blocked_sources;

-- name: DeleteBlockedSource :many
DELETE FROM blocked_sources WHERE id = ? RETURNING value;
