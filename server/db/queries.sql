-- name: GetStories :many
SELECT * FROM stories;

-- name: GetStoriesByQuery :many
SELECT s.*, ts_rank_cd(to_tsvector('english', s.title), query) AS rank
FROM stories s, websearch_to_tsquery('english', $1) query
WHERE query @@ to_tsvector('english', s.title)
ORDER BY rank DESC
LIMIT 10;

-- name: UpsertStory :one
INSERT INTO stories (ext_id, title, url)
VALUES ($1, $2, $3)
ON CONFLICT(ext_id)
DO UPDATE SET
    title = EXCLUDED.title,
    url = EXCLUDED.url
RETURNING *;
