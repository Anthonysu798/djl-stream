-- Copyright notices. Used by persistence/copyrightrepository, and by
-- persistence/accountrepository when an account is deleted.

-- name: AddCopyrightNotice :execrows
-- Not about an account that was deleted a moment ago, because no record of it would
-- say whose channel it was.
INSERT INTO copyright_notices (id, reference, source, received_at, claimant, claimant_email, channel, account_id, happened_at, content, keep_until)
SELECT sqlc.arg('id'), sqlc.arg('reference'), sqlc.arg('source'), sqlc.arg('received_at'), sqlc.arg('claimant'), sqlc.arg('claimant_email'),
	sqlc.arg('channel'), sqlc.arg('account_id'), sqlc.narg('happened_at'), sqlc.arg('content'), sqlc.arg('keep_until')
WHERE sqlc.arg('account_id') = '' OR EXISTS (SELECT 1 FROM accounts WHERE accounts.id = sqlc.arg('account_id'));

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

-- name: CountWaitingCopyrightNotices :one
-- The new ones that came through the form.
SELECT count(*) FROM copyright_notices WHERE state = 'new' AND source = 'form';

-- name: SetCopyrightNoticeRecord :exec
UPDATE copyright_notices SET record_id = ? WHERE id = ?;

-- name: SetCopyrightNoticeHandled :execrows
UPDATE copyright_notices SET state = @state, handled_at = @handled_at, reason = @reason, tell_claimant = @tell_claimant, keep_until = @keep_until
WHERE id = @id AND state = 'new';

-- name: SetCopyrightNoticeTold :exec
UPDATE copyright_notices SET told_at = ?, keep_until = ? WHERE id = ?;

-- name: SetCopyrightNoticeCourt :exec
UPDATE copyright_notices SET court_at = ?, keep_until = ? WHERE id = ?;

-- name: DeleteExpiredCopyrightNotices :execrows
-- None that the operator still has to do something about.
DELETE FROM copyright_notices WHERE keep_until <= ? AND state <> 'new' AND NOT (tell_claimant AND told_at IS NULL);

-- name: GetCopyrightNoticesWithoutRecord :many
-- The new ones about an account that nothing would be left of.
SELECT * FROM copyright_notices
WHERE copyright_notices.account_id = ? AND copyright_notices.state = 'new'
	AND copyright_notices.record_id NOT IN (SELECT account_records.id FROM account_records);

-- name: GetCopyrightNoticesOfRecord :many
SELECT * FROM copyright_notices WHERE record_id = ?;
