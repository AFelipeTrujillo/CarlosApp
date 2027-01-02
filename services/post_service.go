package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"carlosapp/domain"
)

// CreatePostInput is the client-supplied payload for a new post.
// AuthorID is ignored; the service always uses the authenticated user.
type CreatePostInput struct {
	AuthorID     int64
	Title        string
	BodyMarkdown string
	Visibility   string
	Tags         string
}

// UpdatePostInput is the client-supplied payload for editing a post.
type UpdatePostInput struct {
	Title        string
	BodyMarkdown string
	Visibility   string
	Tags         string
}

// PostService enforces visibility and authorship rules.
type PostService struct {
	posts domain.PostRepo
	now   func() time.Time
}

func NewPostService(posts domain.PostRepo) *PostService {
	return &PostService{posts: posts, now: time.Now}
}

func (s *PostService) Create(ctx context.Context, currentUser domain.User, input CreatePostInput) (domain.Post, error) {
	visibility, err := domain.NormalizeVisibility(input.Visibility)
	if err != nil {
		return domain.Post{}, err
	}
	if err := domain.ValidatePost(input.Title, input.BodyMarkdown, visibility); err != nil {
		return domain.Post{}, err
	}

	slug, err := s.uniqueSlug(ctx, domain.Slugify(input.Title))
	if err != nil {
		return domain.Post{}, err
	}
	now := s.now().UTC()
	return s.posts.Create(ctx, domain.Post{
		AuthorID:     currentUser.ID,
		Title:        strings.TrimSpace(input.Title),
		Slug:         slug,
		BodyMarkdown: input.BodyMarkdown,
		Visibility:   visibility,
		Tags:         domain.ParseTags(input.Tags),
		CreatedAt:    now,
		UpdatedAt:    now,
	})
}

func (s *PostService) List(ctx context.Context, currentUser domain.User) ([]domain.Post, error) {
	posts, err := s.posts.ListVisible(ctx, currentUser.ID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Post, 0, len(posts))
	for _, post := range posts {
		if domain.CanRead(post, currentUser.ID) {
			visible = append(visible, post)
		}
	}
	return visible, nil
}

func (s *PostService) GetBySlug(ctx context.Context, currentUser domain.User, slug string) (domain.Post, error) {
	post, err := s.posts.GetVisibleBySlug(ctx, slug, currentUser.ID)
	if err != nil {
		return domain.Post{}, err
	}
	if !domain.CanRead(post, currentUser.ID) {
		return domain.Post{}, domain.ErrNotFound
	}
	return post, nil
}

func (s *PostService) ListByTag(ctx context.Context, currentUser domain.User, rawName string) ([]domain.Post, error) {
	name := domain.NormalizeTag(rawName)
	if name == "" {
		return nil, domain.ErrNotFound
	}
	posts, err := s.posts.ListVisibleByTag(ctx, name, currentUser.ID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Post, 0, len(posts))
	for _, post := range posts {
		if domain.CanRead(post, currentUser.ID) {
			visible = append(visible, post)
		}
	}
	if len(visible) == 0 {
		return nil, domain.ErrNotFound
	}
	return visible, nil
}

func (s *PostService) Update(ctx context.Context, currentUser domain.User, slug string, input UpdatePostInput) (domain.Post, error) {
	post, err := s.GetBySlug(ctx, currentUser, slug)
	if err != nil {
		return domain.Post{}, err
	}
	if post.AuthorID != currentUser.ID {
		return domain.Post{}, domain.ErrForbidden
	}

	visibility, err := domain.NormalizeVisibility(input.Visibility)
	if err != nil {
		return domain.Post{}, err
	}
	if err := domain.ValidatePost(input.Title, input.BodyMarkdown, visibility); err != nil {
		return domain.Post{}, err
	}

	newSlug := post.Slug
	if strings.TrimSpace(input.Title) != post.Title {
		newSlug, err = s.uniqueSlug(ctx, domain.Slugify(input.Title))
		if err != nil {
			return domain.Post{}, err
		}
	}

	post.Title = strings.TrimSpace(input.Title)
	post.Slug = newSlug
	post.BodyMarkdown = input.BodyMarkdown
	post.Visibility = visibility
	post.Tags = domain.ParseTags(input.Tags)
	post.UpdatedAt = s.now().UTC()
	return s.posts.Update(ctx, post)
}

func (s *PostService) Delete(ctx context.Context, currentUser domain.User, slug string) error {
	post, err := s.GetBySlug(ctx, currentUser, slug)
	if err != nil {
		return err
	}
	if post.AuthorID != currentUser.ID {
		return domain.ErrForbidden
	}
	return s.posts.Delete(ctx, post.ID, currentUser.ID)
}

func (s *PostService) uniqueSlug(ctx context.Context, base string) (string, error) {
	slug := base
	for i := 2; i < 1000; i++ {
		exists, err := s.posts.SlugExists(ctx, slug)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	return "", fmt.Errorf("could not allocate unique slug")
}
