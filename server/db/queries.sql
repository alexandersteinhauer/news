-- name: GetStories :many
SELECT * FROM stories;

-- name: UpsertStory :one
INSERT INTO stories (ext_id, title, url)
VALUES ($1, $2, $3)
ON CONFLICT(ext_id)
DO UPDATE SET
    title = EXCLUDED.title,
    url = EXCLUDED.url
RETURNING *;
