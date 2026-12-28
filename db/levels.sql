-- Experience and streaks. Used by persistence/levelrepository.

-- name: GetAccountLevel :one
SELECT * FROM account_levels WHERE account_id = ?;

-- name: AddXP :one
UPDATE account_levels SET xp = xp + sqlc.arg('gained') WHERE account_id = sqlc.arg('account_id') RETURNING xp;

-- name: SaveClaim :one
UPDATE account_levels SET xp = xp + sqlc.arg('gained'), streak_days = sqlc.arg('streak_days'),
	longest_streak = MAX(longest_streak, sqlc.arg('streak_days')), last_claim_day = sqlc.arg('day')
WHERE account_id = sqlc.arg('account_id') RETURNING *;

-- name: GetXPOfDay :many
SELECT source, xp FROM account_xp_days WHERE account_id = ? AND day = ?;

-- name: GetXPOfSource :one
SELECT xp FROM account_xp_days WHERE account_id = ? AND day = ? AND source = ?;

-- name: AddXPOfDay :exec
INSERT INTO account_xp_days (account_id, day, source, xp) VALUES (?, ?, ?, ?)
ON CONFLICT (account_id, day, source) DO UPDATE SET xp = xp + excluded.xp;

-- name: GetDaysWithXP :many
SELECT day FROM account_xp_days WHERE account_id = ? AND day >= ? AND source = ? ORDER BY day;

-- What was earned once and for all has an empty day and stays.
-- name: RemoveOldXPDays :exec
DELETE FROM account_xp_days WHERE account_id = ? AND day > '' AND day < ?;

-- name: GetAllXPDays :many
-- For the copy that people can get of their own data. What is earned once for
-- each channel has the channel in its source, "follow:<id>", and no day.
SELECT account_xp_days.day, account_xp_days.source, account_xp_days.xp, COALESCE(channel_details.username, '') AS channel
FROM account_xp_days
LEFT JOIN channel_details ON account_xp_days.source = 'follow:' || channel_details.id AND channel_details.suspended_at IS NULL
WHERE account_xp_days.account_id = ? ORDER BY account_xp_days.day, account_xp_days.source;
