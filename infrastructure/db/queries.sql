-- name: CreateUser :one
INSERT INTO users (username, password_hash, role)
VALUES (?, ?, ?)
RETURNING id, username, password_hash, role;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: GetUserByUsername :one
SELECT id, username, password_hash, role
FROM users
WHERE username = ?;

-- name: GetUserByID :one
SELECT id, username, password_hash, role
FROM users
WHERE id = ?;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = ?
WHERE id = ?;

-- name: CreatePost :one
INSERT INTO posts (author_id, title, slug, body_markdown, visibility, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, author_id, title, slug, body_markdown, visibility, created_at, updated_at;

-- name: ListVisiblePosts :many
SELECT id, author_id, title, slug, body_markdown, visibility, created_at, updated_at
FROM posts
WHERE visibility = 'family' OR (visibility = 'private' AND author_id = ?)
ORDER BY created_at DESC, id DESC;

-- name: GetVisiblePostBySlug :one
SELECT id, author_id, title, slug, body_markdown, visibility, created_at, updated_at
FROM posts
WHERE slug = ?
  AND (visibility = 'family' OR (visibility = 'private' AND author_id = ?));

-- name: UpdatePost :one
UPDATE posts
SET title = ?, slug = ?, body_markdown = ?, visibility = ?, updated_at = ?
WHERE id = ?
  AND author_id = ?
RETURNING id, author_id, title, slug, body_markdown, visibility, created_at, updated_at;

-- name: DeletePost :execrows
DELETE FROM posts
WHERE id = ?
  AND author_id = ?;

-- name: SlugExists :one
SELECT EXISTS(SELECT 1 FROM posts WHERE slug = ?);
