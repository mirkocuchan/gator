-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE name = $1;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetUsers :many
SELECT * FROM users;

-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetUserName :one
SELECT users.name FROM users INNER JOIN feeds ON users.id = feeds.user_id WHERE feeds.id = $1; 

-- name: GetFeeds :many
SELECT * FROM feeds;

-- name: GetFeedInfo :many
SELECT feeds.name, feeds.url, users.name FROM feeds INNER JOIN users ON feeds.user_id = users.id;