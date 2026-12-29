-- Copyright notices. Used by persistence/copyrightrepository, and by
-- persistence/accountrepository when an account is deleted.

-- name: AddCopyrightNotice :exec
INSERT INTO copyright_notices (id, reference, source, received_at, claimant, claimant_email, channel, account_id, happened_at, content, keep_until)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetCopyrightNotice :one
SELECT * FROM copyright_notices WHERE id = ?;

-- name: GetCopyrightNotices :many
-- The new ones first, then those whose claimant still has to hear about it.
SELECT * FROM copyright_notices
ORDER BY state = 'new' DESC, (tell_claimant AND told_at IS NULL) DESC, received_at DESC, id
LIMIT ? OFFSET ?;

-- name: CountCopyrightNotices :one
SELECT count(*) FROM copyright_notices;

-- name: CountOpenCopyrightNotices :one
-- Those that the operator still has to do something about.
SELECT count(*) FROM copyright_notices WHERE state = 'new' OR (tell_claimant AND told_at IS NULL);

-- name: SetCopyrightNoticeRecord :exec
UPDATE copyright_notices SET record_id = ? WHERE id = ?;

-- name: SetCopyrightNoticeHandled :execrows
UPDATE copyright_notices SET state = @state, handled_at = @handled_at, reason = @reason, tell_claimant = @tell_claimant
WHERE id = @id AND state = 'new';

-- name: SetCopyrightNoticeTold :exec
UPDATE copyright_notices SET told_at = ? WHERE id = ?;

-- name: SetCopyrightNoticeCourt :exec
UPDATE copyright_notices SET court_at = ?, keep_until = ? WHERE id = ?;

-- name: DeleteExpiredCopyrightNotices :execrows
DELETE FROM copyright_notices WHERE keep_until <= ? AND state <> 'new';

-- name: CountCopyrightNoticesWithoutRecord :one
-- The new ones about an account that nothing would be left of.
SELECT count(*) FROM copyright_notices WHERE account_id = ? AND state = 'new' AND record_id = '';

-- name: SetRecordOfNewCopyrightNotices :exec
UPDATE copyright_notices SET record_id = ? WHERE account_id = ? AND state = 'new' AND record_id = '';
