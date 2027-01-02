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

-- name: InsertTag :exec
INSERT OR IGNORE INTO tags (name) VALUES (?);

-- name: GetTagByName :one
SELECT id, name FROM tags WHERE name = ?;

-- name: DeletePostTags :exec
DELETE FROM post_tags WHERE post_id = ?;

-- name: InsertPostTag :exec
INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?);

-- name: ListTagsByPostID :many
SELECT tags.name
FROM post_tags
INNER JOIN tags ON tags.id = post_tags.tag_id
WHERE post_tags.post_id = ?
ORDER BY post_tags.rowid;

-- name: ListVisiblePostTags :many
SELECT post_tags.post_id, tags.name
FROM post_tags
INNER JOIN tags ON tags.id = post_tags.tag_id
INNER JOIN posts ON posts.id = post_tags.post_id
WHERE posts.visibility = 'family' OR (posts.visibility = 'private' AND posts.author_id = ?)
ORDER BY post_tags.rowid;

-- name: ListVisiblePostsByTag :many
SELECT posts.id, posts.author_id, posts.title, posts.slug, posts.body_markdown, posts.visibility, posts.created_at, posts.updated_at
FROM posts
INNER JOIN post_tags ON post_tags.post_id = posts.id
INNER JOIN tags ON tags.id = post_tags.tag_id
WHERE tags.name = ?
  AND (posts.visibility = 'family' OR (posts.visibility = 'private' AND posts.author_id = ?))
ORDER BY posts.created_at DESC, posts.id DESC;
