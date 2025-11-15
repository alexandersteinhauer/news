-- +goose Up
-- +goose StatementBegin
CREATE TABLE stories (
    id         INTEGER PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    ext_id     TEXT UNIQUE NOT NULL, 
    title      TEXT NOT NULL,
    url        TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX stories_title_ts_idx ON stories USING GIN (to_tsvector('english', title));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX stories_title_ts_idx;

DROP TABLE stories;
-- +goose StatementEnd
