-- Emails to everybody with an account. Used by persistence/announcementrepository.

-- name: AddAnnouncement :exec
INSERT INTO announcements (id, subject, body, include_suspended, per_hour, per_day, state, created_at) VALUES (?, ?, ?, ?, ?, ?, 'sending', ?);

-- name: AddAnnouncementRecipients :exec
-- Everybody who has proven to have the address. No two accounts have the same.
INSERT INTO announcement_recipients (announcement_id, account_id, changed_at)
SELECT announcements.id, accounts.id, announcements.created_at FROM announcements, accounts
WHERE announcements.id = ? AND accounts.email_verified_at IS NOT NULL
	AND (accounts.suspended_at IS NULL OR announcements.include_suspended = 1);

-- name: CountAnnouncementAudience :one
SELECT
	COUNT(CASE WHEN email_verified_at IS NOT NULL AND suspended_at IS NULL THEN 1 END) AS active,
	COUNT(CASE WHEN email_verified_at IS NOT NULL AND suspended_at IS NOT NULL THEN 1 END) AS suspended,
	COUNT(CASE WHEN email_verified_at IS NULL THEN 1 END) AS unconfirmed
FROM accounts;

-- name: GetAnnouncement :one
SELECT * FROM announcements WHERE id = ?;

-- name: GetAnnouncements :many
SELECT * FROM announcements ORDER BY created_at DESC LIMIT ?;

-- name: GetSendingAnnouncement :one
SELECT * FROM announcements WHERE state = 'sending' LIMIT 1;

-- name: CountAnnouncementRecipients :many
SELECT state, COUNT(*) AS people FROM announcement_recipients WHERE announcement_id = ? GROUP BY state;

-- name: GetAnnouncementFailures :many
SELECT accounts.username, announcement_recipients.state, announcement_recipients.problem
FROM announcement_recipients JOIN accounts ON accounts.id = announcement_recipients.account_id
WHERE announcement_recipients.announcement_id = ? AND announcement_recipients.state IN ('failed', 'unsure')
ORDER BY announcement_recipients.changed_at LIMIT ?;

-- name: GetNextAnnouncementRecipient :one
-- Leaves out who was suspended or changed the address in the meantime.
SELECT accounts.id, accounts.email FROM announcement_recipients
JOIN accounts ON accounts.id = announcement_recipients.account_id
JOIN announcements ON announcements.id = announcement_recipients.announcement_id
WHERE announcement_recipients.announcement_id = ? AND announcement_recipients.state = 'waiting'
	AND accounts.email_verified_at IS NOT NULL AND (accounts.suspended_at IS NULL OR announcements.include_suspended = 1)
LIMIT 1;

-- name: SetAnnouncementRecipient :exec
UPDATE announcement_recipients SET state = ?, problem = ?, changed_at = ? WHERE announcement_id = ? AND account_id = ?;

-- name: CountAnnouncementAttempt :exec
UPDATE announcements SET last_attempt_at = sqlc.arg('at'), day = sqlc.arg('day'),
	sent_on_day = CASE WHEN day = sqlc.arg('day') THEN sent_on_day + 1 ELSE 1 END
WHERE id = sqlc.arg('id');

-- name: CountAnnouncementsSentOn :one
-- Of all announcements, as they share the limit of the mail provider.
SELECT CAST(COALESCE(SUM(sent_on_day), 0) AS INTEGER) FROM announcements WHERE day = ?;

-- name: SetAnnouncementState :execrows
-- Nothing changes once it is over.
UPDATE announcements SET state = sqlc.arg('state'), problem = sqlc.arg('problem'), ended_at = sqlc.arg('ended_at')
WHERE id = sqlc.arg('id') AND state = 'sending';

-- name: ResumeAnnouncement :exec
UPDATE announcements SET state = 'sending', problem = '', ended_at = NULL, per_hour = ?, per_day = ? WHERE id = ?;

-- name: RetryAnnouncementFailures :exec
UPDATE announcement_recipients SET state = 'waiting', problem = '' WHERE announcement_id = ? AND state = 'failed';

-- name: DropWaitingRecipients :exec
DELETE FROM announcement_recipients WHERE announcement_id = ? AND state = 'waiting';

-- name: GiveUpInterruptedRecipients :exec
UPDATE announcement_recipients SET state = 'unsure', problem = ? WHERE state = 'sending';

-- name: DeleteAnnouncementRecipient :exec
DELETE FROM announcement_recipients WHERE account_id = ?;

-- name: GetAnnouncementsToClean :many
SELECT id FROM announcements WHERE state <> 'sending' AND ended_at <= ? AND list_deleted_at IS NULL;

-- name: KeepAnnouncementTotals :execrows
-- Changes nothing when the operator has just resumed the announcement.
UPDATE announcements SET list_deleted_at = ?, total_waiting = ?, total_sent = ?, total_failed = ?, total_unsure = ? WHERE id = ? AND state <> 'sending' AND list_deleted_at IS NULL;

-- name: DeleteAnnouncementRecipients :exec
DELETE FROM announcement_recipients WHERE announcement_id = ?;

-- name: GetAnnouncementsOfAccount :many
-- For the copy that people can get of their own data. What the mail server said is
-- only for the operator.
SELECT announcements.subject, announcement_recipients.state, announcement_recipients.changed_at
FROM announcement_recipients JOIN announcements ON announcements.id = announcement_recipients.announcement_id
WHERE announcement_recipients.account_id = ? ORDER BY announcement_recipients.changed_at;
