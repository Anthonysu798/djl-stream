-- Chat messages. channel_id is the channel they belong to, and empty for the
-- server's own chat. Used by persistence/chatmessagerepository.

-- name: InsertChatMessage :exec
INSERT INTO messages(id, user_id, body, "eventType", hidden_at, timestamp, image, link, title, subtitle, channel_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetVisibleChannelMessages :many
SELECT messages.id, messages.body, messages.timestamp, users.id AS user_id, users.display_name, users.display_color, users.created_at, users.authenticated_at
FROM messages JOIN users ON users.id = messages.user_id
WHERE messages.channel_id = ? AND messages.eventType = 'CHAT' AND messages.hidden_at IS NULL AND users.disabled_at IS NULL
ORDER BY messages.timestamp DESC LIMIT ?;

-- name: SetChannelMessagesHidden :many
-- Leaves out what belongs to another channel, and returns what was changed.
UPDATE messages SET hidden_at = @hidden_at WHERE channel_id = @channel_id AND id IN (sqlc.slice('ids')) RETURNING id;

-- name: GetChannelsOfMessages :many
SELECT id, channel_id FROM messages WHERE channel_id != '' AND id IN (sqlc.slice('ids'));

-- name: GetMessagesWrittenBy :many
-- In every chat, with the address of the channel. It is empty for the server's
-- own chat.
SELECT messages.channel_id, COALESCE(accounts.username, '') AS channel, messages.body, messages.timestamp, messages.hidden_at
FROM messages
LEFT JOIN channels ON channels.id = messages.channel_id AND messages.channel_id <> ''
LEFT JOIN accounts ON accounts.id = channels.account_id
WHERE messages.user_id = ? AND messages.eventType = 'CHAT'
ORDER BY messages.timestamp;
