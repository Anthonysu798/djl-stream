-- When channels were live. Used by persistence/broadcastrepository.

-- name: AddBroadcast :exec
INSERT INTO broadcasts (id, channel_id, title, category_id, started_at, ip_address) VALUES (?, ?, ?, ?, ?, ?);

-- name: DescribeBroadcast :exec
UPDATE broadcasts SET title = ?, category_id = ? WHERE id = ?;

-- name: AddBroadcastAddress :exec
-- Another place that the stream comes from. A list that is long enough stays as it is.
UPDATE broadcasts SET ip_address = CASE ip_address WHEN '' THEN CAST(@address AS TEXT) ELSE ip_address || ', ' || CAST(@address AS TEXT) END
WHERE id = @id AND length(ip_address) < 1000 AND instr(', ' || ip_address || ',', ', ' || CAST(@address AS TEXT) || ',') = 0;

-- name: AddBroadcastSample :exec
UPDATE broadcasts SET
	peak_viewers = MAX(peak_viewers, CAST(sqlc.arg(peak_viewers) AS INTEGER)),
	viewer_total = viewer_total + CAST(sqlc.arg(viewers) AS INTEGER),
	viewer_samples = viewer_samples + 1,
	last_sample_at = sqlc.arg(sampled_at)
WHERE id = sqlc.arg(id);

-- name: EndBroadcast :exec
UPDATE broadcasts SET ended_at = ?, peak_viewers = MAX(peak_viewers, CAST(sqlc.arg(peak_viewers) AS INTEGER))
WHERE id = sqlc.arg(id);

-- name: GetOpenBroadcasts :many
SELECT * FROM broadcasts WHERE ended_at IS NULL;

-- name: SetChannelLastLive :exec
UPDATE channels SET last_live_at = ? WHERE id = ?;

-- name: GetEndedBroadcasts :many
SELECT sqlc.embed(broadcasts), COALESCE(categories.slug, '') AS category_slug, COALESCE(categories.name, '') AS category_name
FROM broadcasts LEFT JOIN categories ON categories.id = broadcasts.category_id
WHERE broadcasts.channel_id = sqlc.arg(channel_id) AND broadcasts.ended_at IS NOT NULL
ORDER BY broadcasts.started_at DESC LIMIT sqlc.arg(max_count);

-- name: GetBroadcastAddresses :many
-- For the copy that people can get of their own data.
SELECT id, ip_address FROM broadcasts WHERE channel_id = ? AND ip_address <> '';

-- name: GetBroadcastsSince :many
SELECT sqlc.embed(broadcasts), COALESCE(categories.slug, '') AS category_slug, COALESCE(categories.name, '') AS category_name
FROM broadcasts LEFT JOIN categories ON categories.id = broadcasts.category_id
WHERE broadcasts.channel_id = sqlc.arg(channel_id) AND broadcasts.started_at >= sqlc.arg(started_at)
ORDER BY broadcasts.started_at DESC;
