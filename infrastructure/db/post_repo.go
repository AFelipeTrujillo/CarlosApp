package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"carlosapp/domain"
	"carlosapp/infrastructure/db/generated"
)

// PostRepo implements domain.PostRepo with SQLite.
type PostRepo struct {
	db      *sql.DB
	queries *generated.Queries
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db, queries: generated.New(db)}
}

func (r *PostRepo) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Post{}, fmt.Errorf("create post: %w", err)
	}
	defer tx.Rollback()

	q := r.queries.WithTx(tx)
	row, err := q.CreatePost(ctx, generated.CreatePostParams{
		AuthorID:     post.AuthorID,
		Title:        post.Title,
		Slug:         post.Slug,
		BodyMarkdown: post.BodyMarkdown,
		Visibility:   string(post.Visibility),
		CreatedAt:    post.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    post.UpdatedAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return domain.Post{}, fmt.Errorf("create post: %w", err)
	}
	created, err := mapPost(row)
	if err != nil {
		return domain.Post{}, err
	}
	if err := replacePostTags(ctx, q, created.ID, post.Tags); err != nil {
		return domain.Post{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Post{}, fmt.Errorf("create post: %w", err)
	}
	created.Tags = append([]string(nil), post.Tags...)
	return created, nil
}

func (r *PostRepo) ListVisible(ctx context.Context, currentUserID int64) ([]domain.Post, error) {
	rows, err := r.queries.ListVisiblePosts(ctx, currentUserID)
	if err != nil {
		return nil, fmt.Errorf("list visible posts: %w", err)
	}
	posts, err := mapPosts(rows)
	if err != nil {
		return nil, err
	}
	if err := r.attachVisibleTags(ctx, currentUserID, posts); err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *PostRepo) GetVisibleBySlug(ctx context.Context, slug string, currentUserID int64) (domain.Post, error) {
	row, err := r.queries.GetVisiblePostBySlug(ctx, generated.GetVisiblePostBySlugParams{
		Slug:     slug,
		AuthorID: currentUserID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Post{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Post{}, fmt.Errorf("get visible post: %w", err)
	}
	post, err := mapPost(row)
	if err != nil {
		return domain.Post{}, err
	}
	tags, err := r.queries.ListTagsByPostID(ctx, post.ID)
	if err != nil {
		return domain.Post{}, fmt.Errorf("list post tags: %w", err)
	}
	post.Tags = tags
	return post, nil
}

func (r *PostRepo) ListVisibleByTag(ctx context.Context, tagName string, currentUserID int64) ([]domain.Post, error) {
	rows, err := r.queries.ListVisiblePostsByTag(ctx, generated.ListVisiblePostsByTagParams{
		Name:     tagName,
		AuthorID: currentUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("list visible posts by tag: %w", err)
	}
	posts, err := mapPosts(rows)
	if err != nil {
		return nil, err
	}
	if err := r.attachVisibleTags(ctx, currentUserID, posts); err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *PostRepo) Update(ctx context.Context, post domain.Post) (domain.Post, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Post{}, fmt.Errorf("update post: %w", err)
	}
	defer tx.Rollback()

	q := r.queries.WithTx(tx)
	row, err := q.UpdatePost(ctx, generated.UpdatePostParams{
		Title:        post.Title,
		Slug:         post.Slug,
		BodyMarkdown: post.BodyMarkdown,
		Visibility:   string(post.Visibility),
		UpdatedAt:    post.UpdatedAt.UTC().Format(time.RFC3339),
		ID:           post.ID,
		AuthorID:     post.AuthorID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Post{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Post{}, fmt.Errorf("update post: %w", err)
	}
	updated, err := mapPost(row)
	if err != nil {
		return domain.Post{}, err
	}
	if err := replacePostTags(ctx, q, updated.ID, post.Tags); err != nil {
		return domain.Post{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Post{}, fmt.Errorf("update post: %w", err)
	}
	updated.Tags = append([]string(nil), post.Tags...)
	return updated, nil
}

func (r *PostRepo) Delete(ctx context.Context, id int64, authorID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	defer tx.Rollback()

	q := r.queries.WithTx(tx)
	affected, err := q.DeletePost(ctx, generated.DeletePostParams{ID: id, AuthorID: authorID})
	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	if err := q.DeletePostTags(ctx, id); err != nil {
		return fmt.Errorf("delete post tags: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	return nil
}

func (r *PostRepo) SlugExists(ctx context.Context, slug string) (bool, error) {
	exists, err := r.queries.SlugExists(ctx, slug)
	if err != nil {
		return false, fmt.Errorf("slug exists: %w", err)
	}
	return exists, nil
}

func (r *PostRepo) attachVisibleTags(ctx context.Context, currentUserID int64, posts []domain.Post) error {
	if len(posts) == 0 {
		return nil
	}
	rows, err := r.queries.ListVisiblePostTags(ctx, currentUserID)
	if err != nil {
		return fmt.Errorf("list visible post tags: %w", err)
	}
	byPost := make(map[int64][]string, len(posts))
	for _, row := range rows {
		byPost[row.PostID] = append(byPost[row.PostID], row.Name)
	}
	for i := range posts {
		posts[i].Tags = byPost[posts[i].ID]
	}
	return nil
}

func replacePostTags(ctx context.Context, q *generated.Queries, postID int64, tags []string) error {
	if err := q.DeletePostTags(ctx, postID); err != nil {
		return fmt.Errorf("replace post tags: %w", err)
	}
	for _, name := range tags {
		if err := q.InsertTag(ctx, name); err != nil {
			return fmt.Errorf("insert tag: %w", err)
		}
		tag, err := q.GetTagByName(ctx, name)
		if err != nil {
			return fmt.Errorf("get tag: %w", err)
		}
		if err := q.InsertPostTag(ctx, generated.InsertPostTagParams{PostID: postID, TagID: tag.ID}); err != nil {
			return fmt.Errorf("insert post tag: %w", err)
		}
	}
	return nil
}

func mapPosts(rows []generated.Post) ([]domain.Post, error) {
	posts := make([]domain.Post, 0, len(rows))
	for _, row := range rows {
		post, err := mapPost(row)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func mapPost(row generated.Post) (domain.Post, error) {
	createdAt, err := time.Parse(time.RFC3339, row.CreatedAt)
	if err != nil {
		return domain.Post{}, fmt.Errorf("parse created_at: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339, row.UpdatedAt)
	if err != nil {
		return domain.Post{}, fmt.Errorf("parse updated_at: %w", err)
	}
	return domain.Post{
		ID:           row.ID,
		AuthorID:     row.AuthorID,
		Title:        row.Title,
		Slug:         row.Slug,
		BodyMarkdown: row.BodyMarkdown,
		Visibility:   domain.Visibility(row.Visibility),
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}, nil
}

var _ domain.PostRepo = (*PostRepo)(nil)
