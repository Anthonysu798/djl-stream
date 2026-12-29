-- +goose Up
-- +goose StatementBegin
-- Whether search engines may show the channel. A new one starts without, because
-- the site does not know who is under 18. Those that were there keep what they had.
ALTER TABLE channels ADD COLUMN search_engines BOOLEAN NOT NULL DEFAULT 0;
UPDATE channels SET search_engines = 1;
-- For the sitemap, which has only these.
CREATE INDEX IF NOT EXISTS channels_search_engines ON channels (last_live_at) WHERE suspended = 0 AND search_engines = 1;
-- +goose StatementEnd
-- +goose StatementBegin
-- The same as before with the new column.
DROP VIEW IF EXISTS channel_details;
CREATE VIEW channel_details AS
SELECT
	channels.id, channels.account_id, channels.stream_key_hash, channels.title, channels.language, channels.tags,
	channels.tags_key, channels.mature, channels.search_engines, channels.last_live_at, channels.chat_settings, channels.followers, channels.created_at,
	accounts.user_id, accounts.username, accounts.username_key, accounts.avatar, accounts.email_verified_at, accounts.suspended_at,
	COALESCE(categories.id, '') AS category_id, COALESCE(categories.slug, '') AS category_slug, COALESCE(categories.name, '') AS category_name
FROM channels
JOIN accounts ON accounts.id = channels.account_id
LEFT JOIN categories ON categories.id = channels.category_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS channel_details;
CREATE VIEW channel_details AS
SELECT
	channels.id, channels.account_id, channels.stream_key_hash, channels.title, channels.language, channels.tags,
	channels.tags_key, channels.mature, channels.last_live_at, channels.chat_settings, channels.followers, channels.created_at,
	accounts.user_id, accounts.username, accounts.username_key, accounts.avatar, accounts.email_verified_at, accounts.suspended_at,
	COALESCE(categories.id, '') AS category_id, COALESCE(categories.slug, '') AS category_slug, COALESCE(categories.name, '') AS category_name
FROM channels
JOIN accounts ON accounts.id = channels.account_id
LEFT JOIN categories ON categories.id = channels.category_id;
DROP INDEX IF EXISTS channels_search_engines;
ALTER TABLE channels DROP COLUMN search_engines;
-- +goose StatementEnd
