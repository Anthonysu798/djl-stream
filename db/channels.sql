-- Channels, categories, follows, moderators, bans and reports. Used by
-- persistence/channelrepository.

-- name: GetChannelByID :one
SELECT * FROM channel_details WHERE id = ?;

-- name: GetChannelByHandle :one
SELECT * FROM channel_details WHERE username_key = ?;

-- name: GetChannelByAccountID :one
SELECT * FROM channel_details WHERE account_id = ?;

-- name: GetChannelByStreamKeyHash :one
SELECT * FROM channel_details WHERE stream_key_hash = ?;

-- name: GetChannelsByID :many
SELECT * FROM channel_details WHERE id IN (sqlc.slice('ids'));

-- The ids of all channels that are not suspended, the ones that were live last
-- first. There is a query for each filter, because each has an index that is in
-- order already. They read no more than they return.
-- name: GetListedChannels :many
SELECT id FROM channels WHERE suspended = 0
ORDER BY last_live_at DESC, created_at DESC, id DESC LIMIT ?;

-- name: GetListedChannelsOfCategory :many
SELECT id FROM channels WHERE suspended = 0 AND category_id = ?
ORDER BY last_live_at DESC, created_at DESC, id DESC LIMIT ?;

-- name: GetListedChannelsInLanguage :many
SELECT id FROM channels WHERE suspended = 0 AND language = ?
ORDER BY last_live_at DESC, created_at DESC, id DESC LIMIT ?;

-- name: GetListedChannelsInAnyVariant :many
SELECT id FROM channels WHERE suspended = 0 AND language_base = ?
ORDER BY last_live_at DESC, created_at DESC, id DESC LIMIT ?;

-- name: GetListedChannelsOfCategoryInLanguage :many
SELECT id FROM channels WHERE suspended = 0 AND category_id = ? AND language = ?
ORDER BY last_live_at DESC, created_at DESC, id DESC LIMIT ?;

-- name: GetListedChannelsOfCategoryInAnyVariant :many
SELECT id FROM channels WHERE suspended = 0 AND category_id = ? AND language_base = ?
ORDER BY last_live_at DESC, created_at DESC, id DESC LIMIT ?;

-- For the sitemap: the channels that search engines may show and that were live
-- since then, the latest first.
-- name: GetChannelsForSearchEngines :many
SELECT accounts.username, channels.last_live_at FROM channels
JOIN accounts ON accounts.id = channels.account_id
WHERE channels.suspended = 0 AND channels.search_engines = 1 AND channels.last_live_at >= sqlc.arg('since')
ORDER BY channels.last_live_at DESC LIMIT sqlc.arg('max_results');

-- What the search looks through, for the channels that were live last.
-- name: GetSearchableChannels :many
SELECT channels.id, accounts.username_key, channels.tags_key FROM channels
JOIN accounts ON accounts.id = channels.account_id
WHERE channels.suspended = 0
ORDER BY channels.last_live_at DESC, channels.created_at DESC, channels.id DESC LIMIT ?;

-- The handles from one text up to another, in their order. The limit inside is
-- for a crowd of suspended accounts with similar names.
-- name: GetChannelsByHandleRange :many
SELECT channels.id, named.username_key FROM (
	SELECT accounts.id, accounts.username_key FROM accounts
	WHERE accounts.username_key >= sqlc.arg('first') AND accounts.username_key < sqlc.arg('after')
	ORDER BY accounts.username_key LIMIT 200
) AS named
JOIN channels ON channels.account_id = named.id
WHERE channels.suspended = 0
ORDER BY named.username_key LIMIT sqlc.arg('max_results');

-- name: GetChannelProfile :one
SELECT bio, links, banner FROM accounts WHERE id = ?;

-- name: UpdateChannelDetails :execrows
UPDATE channels SET title = sqlc.arg('title'), category_id = sqlc.arg('category_id'),
	language = sqlc.arg('language'), language_base = sqlc.arg('language_base'),
	tags = sqlc.arg('tags'), tags_key = sqlc.arg('tags_key'), mature = sqlc.arg('mature'),
	-- NULL keeps what there is.
	search_engines = COALESCE(sqlc.narg('search_engines'), search_engines)
WHERE id = sqlc.arg('id');

-- name: UpdateChannelChatSettings :execrows
UPDATE channels SET chat_settings = ? WHERE id = ?;

-- name: GetChannelStreamKey :one
SELECT stream_key FROM channels WHERE id = ?;

-- name: UpdateChannelStreamKey :execrows
UPDATE channels SET stream_key = ?, stream_key_hash = ? WHERE id = ?;

-- name: GetMemberIDByUserID :one
SELECT id FROM accounts WHERE user_id = ?;

-- name: GetMemberIDByUsername :one
SELECT id FROM accounts WHERE username_key = ?;

-- What an account is to a channel. owner_id is empty for a channel that does
-- not exist.
-- name: GetChannelMember :one
SELECT accounts.id, accounts.user_id, accounts.username, accounts.created_at, accounts.email_verified_at, accounts.suspended_at,
	COALESCE(account_levels.xp, 0) AS xp, COALESCE(channels.account_id, '') AS owner_id,
	channel_follows.created_at AS followed_at, channel_moderators.created_at AS moderator_since,
	channel_bans.created_at AS banned_at, channel_bans.expires_at AS banned_until
FROM accounts
LEFT JOIN account_levels ON account_levels.account_id = accounts.id
LEFT JOIN channels ON channels.id = sqlc.arg('channel_id')
LEFT JOIN channel_follows ON channel_follows.account_id = accounts.id AND channel_follows.channel_id = channels.id
LEFT JOIN channel_moderators ON channel_moderators.account_id = accounts.id AND channel_moderators.channel_id = channels.id
LEFT JOIN channel_bans ON channel_bans.account_id = accounts.id AND channel_bans.channel_id = channels.id
WHERE accounts.id = sqlc.arg('account_id');

-- Nothing is added when the account or the channel was deleted meanwhile.
-- name: AddChannelFollow :execrows
INSERT OR IGNORE INTO channel_follows (account_id, channel_id, created_at)
SELECT accounts.id, channels.id, sqlc.arg('created_at') FROM accounts, channels
WHERE accounts.id = sqlc.arg('account_id') AND channels.id = sqlc.arg('channel_id');

-- name: RemoveChannelFollow :execrows
DELETE FROM channel_follows WHERE account_id = ? AND channel_id = ?;

-- name: GetFollowedChannels :many
SELECT sqlc.embed(channel_details) FROM channel_follows
JOIN channel_details ON channel_details.id = channel_follows.channel_id
WHERE channel_follows.account_id = ? AND channel_details.suspended_at IS NULL
ORDER BY channel_details.last_live_at DESC, channel_follows.created_at DESC LIMIT ?;

-- name: CountFollowedChannels :one
SELECT COUNT(*) FROM channel_follows
JOIN channel_details ON channel_details.id = channel_follows.channel_id
WHERE channel_follows.account_id = ? AND channel_details.suspended_at IS NULL;

-- name: CountChannelFollowers :one
SELECT followers FROM channels WHERE id = ?;

-- name: GetChannelFollowers :many
SELECT accounts.username, accounts.avatar, COALESCE(account_levels.xp, 0) AS xp, channel_follows.created_at
FROM channel_follows
JOIN accounts ON accounts.id = channel_follows.account_id
LEFT JOIN account_levels ON account_levels.account_id = accounts.id
WHERE channel_follows.channel_id = ? AND accounts.suspended_at IS NULL
ORDER BY channel_follows.created_at DESC LIMIT ? OFFSET ?;

-- Times are saved in UTC, so the first ten characters are the UTC day.
-- name: CountNewChannelFollowersPerDay :many
SELECT CAST(substr(created_at, 1, 10) AS TEXT) AS day, COUNT(*) AS followers FROM channel_follows
WHERE channel_id = ? AND created_at >= ? GROUP BY day;

-- name: AddChannelModerator :execrows
INSERT OR IGNORE INTO channel_moderators (channel_id, account_id, created_at)
SELECT channels.id, accounts.id, sqlc.arg('created_at') FROM accounts, channels
WHERE accounts.id = sqlc.arg('account_id') AND channels.id = sqlc.arg('channel_id');

-- name: RemoveChannelModerator :execrows
DELETE FROM channel_moderators WHERE channel_id = ? AND account_id = ?;

-- name: CountChannelModerators :one
SELECT COUNT(*) FROM channel_moderators WHERE channel_id = ?;

-- name: IsChannelModerator :one
SELECT COUNT(*) FROM channel_moderators WHERE channel_id = ? AND account_id = ?;

-- name: GetChannelModerators :many
SELECT accounts.username, accounts.avatar, COALESCE(account_levels.xp, 0) AS xp, channel_moderators.created_at
FROM channel_moderators
JOIN accounts ON accounts.id = channel_moderators.account_id
LEFT JOIN account_levels ON account_levels.account_id = accounts.id
WHERE channel_moderators.channel_id = ? AND accounts.suspended_at IS NULL
ORDER BY channel_moderators.created_at;

-- name: SaveChannelBan :execrows
INSERT OR REPLACE INTO channel_bans (channel_id, account_id, reason, created_by, created_at, expires_at)
SELECT channels.id, accounts.id, sqlc.arg('reason'), sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.narg('expires_at') FROM accounts, channels
WHERE accounts.id = sqlc.arg('account_id') AND channels.id = sqlc.arg('channel_id');

-- name: RemoveChannelBan :execrows
DELETE FROM channel_bans WHERE channel_id = ? AND account_id = ?;

-- name: RemoveExpiredChannelBans :exec
DELETE FROM channel_bans WHERE channel_id = ? AND expires_at <= ?;

-- name: CountChannelBans :one
SELECT COUNT(*) FROM channel_bans
JOIN accounts ON accounts.id = channel_bans.account_id
WHERE channel_bans.channel_id = ? AND (channel_bans.expires_at IS NULL OR channel_bans.expires_at > ?);

-- name: GetChannelBans :many
SELECT accounts.username, accounts.avatar, COALESCE(account_levels.xp, 0) AS xp,
	channel_bans.created_at, channel_bans.expires_at, channel_bans.reason
FROM channel_bans
JOIN accounts ON accounts.id = channel_bans.account_id
LEFT JOIN account_levels ON account_levels.account_id = accounts.id
WHERE channel_bans.channel_id = ? AND (channel_bans.expires_at IS NULL OR channel_bans.expires_at > ?)
ORDER BY channel_bans.created_at DESC LIMIT ? OFFSET ?;

-- name: GetCategories :many
SELECT * FROM categories ORDER BY position, name;

-- name: GetCategoryBySlug :one
SELECT * FROM categories WHERE slug = ?;

-- name: RenameCategory :execrows
UPDATE categories SET name = ? WHERE slug = ?;

-- name: AddCategory :exec
INSERT INTO categories (id, slug, name, position)
SELECT sqlc.arg('id'), sqlc.arg('slug'), sqlc.arg('name'), COALESCE(MAX(position), 0) + 10 FROM categories;

-- name: RemoveCategoryFromChannels :exec
UPDATE channels SET category_id = '' WHERE category_id = ?;

-- name: DeleteCategory :exec
DELETE FROM categories WHERE id = ?;

-- name: AddChannelReport :execrows
-- Somebody can have one open report about a channel, and one more for each
-- urgent reason: those must not get lost behind an earlier one about spam. The
-- server's own channel has no row in channels and no account.
INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, details, created_at, broadcast_id, urgent, reporter_confirmed)
SELECT sqlc.arg('id'), sqlc.arg('channel_id'), sqlc.arg('account_id'), accounts.id, sqlc.arg('reason'), sqlc.arg('details'), sqlc.arg('created_at'), sqlc.arg('broadcast_id'), sqlc.arg('urgent'), sqlc.arg('reporter_confirmed') FROM accounts
WHERE accounts.id = sqlc.arg('reporter_id')
AND (sqlc.arg('channel_id') = '' OR EXISTS (SELECT 1 FROM channels WHERE channels.id = sqlc.arg('channel_id')))
AND NOT EXISTS (
	SELECT 1 FROM channel_reports
	WHERE channel_reports.channel_id = sqlc.arg('channel_id') AND channel_reports.message_id = '' AND channel_reports.reporter_id = accounts.id AND channel_reports.resolved_at IS NULL
		AND (channel_reports.reason = sqlc.arg('reason') OR NOT sqlc.arg('urgent'))
);

-- name: GetMessageAuthor :one
-- The account of who wrote a message in a channel, or empty once it was deleted. In
-- the server's own chat there are guests, who never had one, and they are left out.
SELECT COALESCE(accounts.id, '') AS id FROM messages LEFT JOIN accounts ON accounts.user_id = messages.user_id
WHERE messages.id = @message_id AND messages.channel_id = @channel_id AND messages.eventType = 'CHAT'
	AND (accounts.id IS NOT NULL OR messages.channel_id <> '');

-- name: HasConfirmedAddress :one
SELECT count(*) FROM accounts WHERE id = ? AND email_verified_at IS NOT NULL;

-- name: CountOpenReportsOfReporter :one
SELECT count(*) FROM channel_reports WHERE reporter_id = ? AND resolved_at IS NULL AND urgent = ?;

-- name: AddMessageReport :execrows
-- With a copy of the message. For each message the same goes as for a channel.
INSERT INTO channel_reports (id, channel_id, account_id, reporter_id, reason, details, created_at, broadcast_id, urgent, message_id, message_body, message_at, message_hidden, reporter_confirmed)
SELECT sqlc.arg('id'), messages.channel_id, COALESCE(authors.id, ''), reporters.id, sqlc.arg('reason'), sqlc.arg('details'), sqlc.arg('created_at'), sqlc.arg('broadcast_id'), sqlc.arg('urgent'),
	messages.id, COALESCE(messages.body, ''), messages.timestamp, messages.hidden_at IS NOT NULL, sqlc.arg('reporter_confirmed')
FROM messages LEFT JOIN accounts AS authors ON authors.user_id = messages.user_id JOIN accounts AS reporters ON reporters.id = sqlc.arg('reporter_id')
WHERE messages.id = sqlc.arg('message_id') AND NOT EXISTS (
	SELECT 1 FROM channel_reports
	WHERE channel_reports.message_id = messages.id AND channel_reports.reporter_id = reporters.id AND channel_reports.resolved_at IS NULL
		AND (channel_reports.reason = sqlc.arg('reason') OR NOT sqlc.arg('urgent'))
);

-- name: GetOpenChannelReports :many
-- The urgent ones first, then those of people with a confirmed address, then the
-- oldest. The reporter is empty once their account was deleted, and the channel once
-- it is gone. The page is found first, so that the rest is only read for that.
SELECT sqlc.embed(channel_reports), COALESCE(owners.username, '') AS channel, COALESCE(reported.username, '') AS username, reported.suspended_at IS NOT NULL AS suspended,
	COALESCE(reporters.username, '') AS reporter, COALESCE(broadcasts.title, '') AS broadcast_title, broadcasts.started_at AS broadcast_started_at
FROM channel_reports
LEFT JOIN channels ON channels.id = channel_reports.channel_id
LEFT JOIN accounts AS owners ON owners.id = channels.account_id
LEFT JOIN accounts AS reported ON reported.id = channel_reports.account_id
LEFT JOIN accounts AS reporters ON reporters.id = channel_reports.reporter_id
LEFT JOIN broadcasts ON broadcasts.id = channel_reports.broadcast_id
WHERE channel_reports.id IN (
	SELECT listed.id FROM channel_reports AS listed WHERE listed.resolved_at IS NULL
	ORDER BY listed.urgent DESC, listed.reporter_confirmed DESC, listed.created_at, listed.id LIMIT @max_count OFFSET @start
)
ORDER BY channel_reports.urgent DESC, channel_reports.reporter_confirmed DESC, channel_reports.created_at, channel_reports.id;

-- name: CountOpenChannelReports :one
SELECT count(*) AS total, count(CASE WHEN urgent THEN 1 END) AS urgent FROM channel_reports WHERE resolved_at IS NULL;

-- name: ResolveChannelReport :execrows
UPDATE channel_reports SET resolved_at = sqlc.arg('resolved_at'), resolution = sqlc.arg('resolution')
WHERE id = sqlc.arg('id') AND resolved_at IS NULL;

-- name: GetReportedAccount :one
-- The username of whom a report is about. It is empty for the server's own channel,
-- and for a message of somebody who had deleted their account.
SELECT COALESCE(accounts.username, '') AS username, channel_reports.message_id FROM channel_reports
LEFT JOIN accounts ON accounts.id = channel_reports.account_id
WHERE channel_reports.id = ?;

-- name: ClearChannelTexts :exec
-- What the owner wrote about the channel, for an operator who takes it down.
UPDATE channels SET title = '', tags = '[]', tags_key = '' WHERE account_id = ?;

-- name: ClearChatRules :exec
-- Only the text. The settings of the chat stay.
UPDATE channels SET chat_settings = json_set(chat_settings, '$.rules', '') WHERE account_id = ? AND json_valid(chat_settings);

-- name: ClearBroadcastTitles :exec
UPDATE broadcasts SET title = '' WHERE channel_id = ?;

-- For the copy that people can get of their own data. Channels that nobody can
-- see are left out, except from what the person did.

-- name: GetFollowsOfAccount :many
SELECT channel_details.username, channel_follows.created_at FROM channel_follows
JOIN channel_details ON channel_details.id = channel_follows.channel_id
WHERE channel_follows.account_id = ? AND channel_details.suspended_at IS NULL
ORDER BY channel_follows.created_at;

-- name: GetModeratorRolesOfAccount :many
SELECT channel_details.username, channel_moderators.created_at FROM channel_moderators
JOIN channel_details ON channel_details.id = channel_moderators.channel_id
WHERE channel_moderators.account_id = ? AND channel_details.suspended_at IS NULL
ORDER BY channel_moderators.created_at;

-- name: GetBansOfAccount :many
SELECT channel_details.username, channel_bans.created_at, channel_bans.expires_at, channel_bans.reason FROM channel_bans
JOIN channel_details ON channel_details.id = channel_bans.channel_id
WHERE channel_bans.account_id = ? AND channel_details.suspended_at IS NULL
ORDER BY channel_bans.created_at;

-- name: GetBansMadeElsewhere :many
-- Only where the person moderates now, as others can't see the list of bans.
SELECT channel_details.username AS channel, accounts.username, channel_bans.created_at, channel_bans.expires_at, channel_bans.reason
FROM channel_bans
JOIN channel_details ON channel_details.id = channel_bans.channel_id
JOIN accounts ON accounts.id = channel_bans.account_id
JOIN channel_moderators ON channel_moderators.channel_id = channel_bans.channel_id AND channel_moderators.account_id = channel_bans.created_by
WHERE channel_bans.created_by = ? AND channel_details.suspended_at IS NULL
ORDER BY channel_bans.created_at;

-- name: GetReportsOfAccount :many
-- What somebody reported. The author is that of a message, or the owner of the
-- channel.
SELECT sqlc.embed(channel_reports), COALESCE(owners.username, '') AS channel, COALESCE(reported.username, '') AS author
FROM channel_reports
LEFT JOIN channels ON channels.id = channel_reports.channel_id
LEFT JOIN accounts AS owners ON owners.id = channels.account_id
LEFT JOIN accounts AS reported ON reported.id = channel_reports.account_id
WHERE channel_reports.reporter_id = ?
ORDER BY channel_reports.created_at;
