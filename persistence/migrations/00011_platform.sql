-- +goose Up
-- +goose StatementBegin
-- People who signed up. user_id is their identity in chat.
CREATE TABLE IF NOT EXISTS accounts (
	"id" TEXT NOT NULL PRIMARY KEY,
	"user_id" TEXT NOT NULL UNIQUE,
	"username" TEXT NOT NULL,
	-- The username in lower case, which is what has to be unique.
	"username_key" TEXT NOT NULL UNIQUE,
	"email" TEXT NOT NULL,
	"email_key" TEXT NOT NULL UNIQUE,
	"email_verified_at" TIMESTAMP,
	"password_hash" TEXT NOT NULL,
	"bio" TEXT NOT NULL DEFAULT '',
	-- A JSON list of {"platform", "url"}.
	"links" TEXT NOT NULL DEFAULT '[]',
	-- File names within the media directory. Empty when there is none.
	"avatar" TEXT NOT NULL DEFAULT '',
	"banner" TEXT NOT NULL DEFAULT '',
	"language" TEXT NOT NULL DEFAULT '',
	"theme" TEXT NOT NULL DEFAULT '',
	"created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	"suspended_at" TIMESTAMP,
	"suspended_reason" TEXT NOT NULL DEFAULT ''
);
-- +goose StatementEnd
-- +goose StatementBegin
-- Signed-in browsers. token_hash is the SHA-256 of what the cookie holds.
CREATE TABLE IF NOT EXISTS account_sessions (
	"id" TEXT NOT NULL PRIMARY KEY,
	"token_hash" TEXT NOT NULL UNIQUE,
	"account_id" TEXT NOT NULL,
	-- The token in user_access_tokens that this browser chats with. It ends
	-- with the session.
	"chat_token" TEXT NOT NULL DEFAULT '',
	"created_at" TIMESTAMP NOT NULL,
	"last_seen_at" TIMESTAMP NOT NULL,
	"expires_at" TIMESTAMP NOT NULL,
	"user_agent" TEXT NOT NULL DEFAULT '',
	"ip_address" TEXT NOT NULL DEFAULT '',
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
CREATE INDEX IF NOT EXISTS account_sessions_account ON account_sessions (account_id);
CREATE INDEX IF NOT EXISTS account_sessions_chat ON account_sessions (chat_token);
-- +goose StatementEnd
-- +goose StatementBegin
-- Codes sent by email. One of each purpose per account: a new one replaces it.
CREATE TABLE IF NOT EXISTS account_codes (
	"account_id" TEXT NOT NULL,
	"purpose" TEXT NOT NULL,
	"code_hash" TEXT NOT NULL,
	-- The address the code proves, for a change of email address.
	"email" TEXT NOT NULL DEFAULT '',
	"attempts" INTEGER NOT NULL DEFAULT 0,
	"created_at" TIMESTAMP NOT NULL,
	"expires_at" TIMESTAMP NOT NULL,
	PRIMARY KEY (account_id, purpose),
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS account_levels (
	"account_id" TEXT NOT NULL PRIMARY KEY,
	"xp" INTEGER NOT NULL DEFAULT 0,
	"streak_days" INTEGER NOT NULL DEFAULT 0,
	"longest_streak" INTEGER NOT NULL DEFAULT 0,
	-- The UTC day of the latest daily reward, as YYYY-MM-DD.
	"last_claim_day" TEXT NOT NULL DEFAULT '',
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
-- +goose StatementEnd
-- +goose StatementBegin
-- What an account earned per UTC day and source, for the daily limits. What can
-- be earned only once has an empty day.
CREATE TABLE IF NOT EXISTS account_xp_days (
	"account_id" TEXT NOT NULL,
	"day" TEXT NOT NULL,
	"source" TEXT NOT NULL,
	"xp" INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (account_id, day, source),
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS categories (
	"id" TEXT NOT NULL PRIMARY KEY,
	"slug" TEXT NOT NULL UNIQUE,
	"name" TEXT NOT NULL,
	"position" INTEGER NOT NULL DEFAULT 0
);
INSERT OR IGNORE INTO categories (id, slug, name, position) VALUES
	('just-chatting', 'just-chatting', 'Just Chatting', 10),
	('dj-sets', 'dj-sets', 'DJ Sets', 20),
	('music', 'music', 'Music', 30),
	('games', 'games', 'Games', 40),
	('irl', 'irl', 'IRL', 50),
	('art', 'art', 'Art', 60),
	('talk-shows', 'talk-shows', 'Talk Shows & Podcasts', 70),
	('sports', 'sports', 'Sports', 80),
	('fitness', 'fitness', 'Fitness & Health', 90),
	('food', 'food', 'Food & Cooking', 100),
	('software', 'software', 'Software Development', 110),
	('learning', 'learning', 'Learning', 120),
	('travel', 'travel', 'Travel & Outdoors', 130),
	('makers', 'makers', 'Makers & Crafting', 140),
	('events', 'events', 'Events', 150),
	('asmr', 'asmr', 'ASMR', 160);
-- +goose StatementEnd
-- +goose StatementBegin
-- One channel per account. Its address is the username of the account.
CREATE TABLE IF NOT EXISTS channels (
	"id" TEXT NOT NULL PRIMARY KEY,
	"account_id" TEXT NOT NULL UNIQUE,
	"stream_key" TEXT NOT NULL,
	-- The SHA-256 of the stream key, which is what an incoming stream is
	-- looked up by.
	"stream_key_hash" TEXT NOT NULL UNIQUE,
	"title" TEXT NOT NULL DEFAULT '',
	"category_id" TEXT NOT NULL DEFAULT '',
	"language" TEXT NOT NULL DEFAULT '',
	-- The language without script and region, to find all variants of it.
	"language_base" TEXT NOT NULL DEFAULT '',
	-- A JSON list of strings.
	"tags" TEXT NOT NULL DEFAULT '[]',
	-- The tags in lower case with a line break before each, for the search.
	"tags_key" TEXT NOT NULL DEFAULT '',
	"mature" BOOLEAN NOT NULL DEFAULT 0,
	"last_live_at" TIMESTAMP,
	-- models.ChatSettings as JSON.
	"chat_settings" TEXT NOT NULL DEFAULT '{}',
	-- Follows accounts.suspended_at through a trigger, so that lists can leave
	-- these channels out without looking at the account.
	"suspended" BOOLEAN NOT NULL DEFAULT 0,
	-- How many rows channel_follows has for the channel, also through triggers and
	-- without the accounts that are suspended. Every list shows it, and counting
	-- takes longer the more there are.
	"followers" INTEGER NOT NULL DEFAULT 0,
	"created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
-- One for each way to filter the list of all channels, which anybody can ask
-- for. Each has everything that a page of the list needs, in its order.
CREATE INDEX IF NOT EXISTS channels_listed ON channels (last_live_at, created_at, id) WHERE suspended = 0;
CREATE INDEX IF NOT EXISTS channels_listed_category ON channels (category_id, last_live_at, created_at, id) WHERE suspended = 0;
CREATE INDEX IF NOT EXISTS channels_listed_language ON channels (language, last_live_at, created_at, id) WHERE suspended = 0;
CREATE INDEX IF NOT EXISTS channels_listed_base ON channels (language_base, last_live_at, created_at, id) WHERE suspended = 0;
CREATE INDEX IF NOT EXISTS channels_listed_category_language ON channels (category_id, language, last_live_at, created_at, id) WHERE suspended = 0;
CREATE INDEX IF NOT EXISTS channels_listed_category_base ON channels (category_id, language_base, last_live_at, created_at, id) WHERE suspended = 0;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS accounts_suspended AFTER UPDATE OF suspended_at ON accounts BEGIN
	UPDATE channels SET suspended = NEW.suspended_at IS NOT NULL WHERE account_id = NEW.id;
	UPDATE channels SET followers = followers + (OLD.suspended_at IS NOT NULL) - (NEW.suspended_at IS NOT NULL)
	WHERE id IN (SELECT channel_id FROM channel_follows WHERE account_id = NEW.id);
END;
-- +goose StatementEnd
-- +goose StatementBegin
-- A channel with what is known about it elsewhere. The stream key is left out.
CREATE VIEW IF NOT EXISTS channel_details AS
SELECT
	channels.id, channels.account_id, channels.stream_key_hash, channels.title, channels.language, channels.tags,
	channels.tags_key, channels.mature, channels.last_live_at, channels.chat_settings, channels.followers, channels.created_at,
	accounts.user_id, accounts.username, accounts.username_key, accounts.avatar, accounts.email_verified_at, accounts.suspended_at,
	COALESCE(categories.id, '') AS category_id, COALESCE(categories.slug, '') AS category_slug, COALESCE(categories.name, '') AS category_name
FROM channels
JOIN accounts ON accounts.id = channels.account_id
LEFT JOIN categories ON categories.id = channels.category_id;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS channel_follows (
	"account_id" TEXT NOT NULL,
	"channel_id" TEXT NOT NULL,
	"created_at" TIMESTAMP NOT NULL,
	PRIMARY KEY (account_id, channel_id),
	FOREIGN KEY(account_id) REFERENCES accounts(id),
	FOREIGN KEY(channel_id) REFERENCES channels(id)
);
CREATE INDEX IF NOT EXISTS channel_follows_channel ON channel_follows (channel_id, created_at);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS channel_followed AFTER INSERT ON channel_follows BEGIN
	UPDATE channels SET followers = followers + 1
	WHERE id = NEW.channel_id AND NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.account_id AND suspended_at IS NOT NULL);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER IF NOT EXISTS channel_unfollowed AFTER DELETE ON channel_follows BEGIN
	UPDATE channels SET followers = followers - 1
	WHERE id = OLD.channel_id AND NOT EXISTS (SELECT 1 FROM accounts WHERE id = OLD.account_id AND suspended_at IS NOT NULL);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS channel_moderators (
	"channel_id" TEXT NOT NULL,
	"account_id" TEXT NOT NULL,
	"created_at" TIMESTAMP NOT NULL,
	PRIMARY KEY (channel_id, account_id),
	FOREIGN KEY(channel_id) REFERENCES channels(id),
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
CREATE INDEX IF NOT EXISTS channel_moderators_account ON channel_moderators (account_id);
-- +goose StatementEnd
-- +goose StatementBegin
-- Who can't chat in a channel. Without expires_at it is for good.
CREATE TABLE IF NOT EXISTS channel_bans (
	"channel_id" TEXT NOT NULL,
	"account_id" TEXT NOT NULL,
	"reason" TEXT NOT NULL DEFAULT '',
	"created_by" TEXT NOT NULL,
	"created_at" TIMESTAMP NOT NULL,
	"expires_at" TIMESTAMP,
	PRIMARY KEY (channel_id, account_id),
	FOREIGN KEY(channel_id) REFERENCES channels(id),
	FOREIGN KEY(account_id) REFERENCES accounts(id)
);
-- +goose StatementEnd
-- +goose StatementBegin
-- Every time a channel was live. ended_at is empty while it still is.
CREATE TABLE IF NOT EXISTS broadcasts (
	"id" TEXT NOT NULL PRIMARY KEY,
	"channel_id" TEXT NOT NULL,
	"title" TEXT NOT NULL DEFAULT '',
	"category_id" TEXT NOT NULL DEFAULT '',
	"started_at" TIMESTAMP NOT NULL,
	"ended_at" TIMESTAMP,
	"peak_viewers" INTEGER NOT NULL DEFAULT 0,
	-- The average is viewer_total / viewer_samples.
	"viewer_total" INTEGER NOT NULL DEFAULT 0,
	"viewer_samples" INTEGER NOT NULL DEFAULT 0,
	-- When the viewers were last counted, which says how long the broadcast was
	-- when the server could not record its end.
	"last_sample_at" TIMESTAMP,
	FOREIGN KEY(channel_id) REFERENCES channels(id)
);
CREATE INDEX IF NOT EXISTS broadcasts_channel ON broadcasts (channel_id, started_at);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS channel_reports (
	"id" TEXT NOT NULL PRIMARY KEY,
	"channel_id" TEXT NOT NULL,
	"reporter_id" TEXT NOT NULL,
	"reason" TEXT NOT NULL,
	"details" TEXT NOT NULL DEFAULT '',
	"created_at" TIMESTAMP NOT NULL,
	"resolved_at" TIMESTAMP,
	FOREIGN KEY(channel_id) REFERENCES channels(id),
	FOREIGN KEY(reporter_id) REFERENCES accounts(id)
);
CREATE INDEX IF NOT EXISTS channel_reports_open ON channel_reports (resolved_at, created_at);
-- +goose StatementEnd
-- +goose StatementBegin
-- The channel a chat message belongs to. Empty is the server's own channel.
ALTER TABLE messages ADD COLUMN channel_id TEXT NOT NULL DEFAULT '';

-- A moderator of the server's own chat can only keep an address out of that one.
ALTER TABLE ip_bans ADD COLUMN own_chat_only BOOLEAN NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS messages_channel ON messages (channel_id, timestamp);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS messages_channel;
ALTER TABLE messages DROP COLUMN channel_id;
ALTER TABLE ip_bans DROP COLUMN own_chat_only;
DROP TRIGGER IF EXISTS channel_unfollowed;
DROP TRIGGER IF EXISTS channel_followed;
DROP TRIGGER IF EXISTS accounts_suspended;
DROP VIEW IF EXISTS channel_details;
DROP TABLE IF EXISTS channel_reports;
DROP TABLE IF EXISTS broadcasts;
DROP TABLE IF EXISTS channel_bans;
DROP TABLE IF EXISTS channel_moderators;
DROP TABLE IF EXISTS channel_follows;
DROP TABLE IF EXISTS channels;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS account_xp_days;
DROP TABLE IF EXISTS account_levels;
DROP TABLE IF EXISTS account_codes;
DROP TABLE IF EXISTS account_sessions;
DROP TABLE IF EXISTS accounts;
-- +goose StatementEnd
