-- +goose Up

CREATE TABLE feeds (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name string,
    url UNIQUE,
    user_id UUID
);

-- +goose Down
DROP TABLE feeds;
