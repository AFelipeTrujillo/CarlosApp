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
	queries *generated.Queries
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{queries: generated.New(db)}
}

func (r *PostRepo) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	row, err := r.queries.CreatePost(ctx, generated.CreatePostParams{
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
	return mapPost(row)
}

func (r *PostRepo) ListVisible(ctx context.Context, currentUserID int64) ([]domain.Post, error) {
	rows, err := r.queries.ListVisiblePosts(ctx, currentUserID)
	if err != nil {
		return nil, fmt.Errorf("list visible posts: %w", err)
	}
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
	return mapPost(row)
}

func (r *PostRepo) Update(ctx context.Context, post domain.Post) (domain.Post, error) {
	row, err := r.queries.UpdatePost(ctx, generated.UpdatePostParams{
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
	return mapPost(row)
}

func (r *PostRepo) Delete(ctx context.Context, id int64, authorID int64) error {
	affected, err := r.queries.DeletePost(ctx, generated.DeletePostParams{ID: id, AuthorID: authorID})
	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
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
