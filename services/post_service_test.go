package services

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"carlosapp/domain"
)

type memoryPostRepo struct {
	posts  []domain.Post
	nextID int64
}

func (m *memoryPostRepo) Create(_ context.Context, post domain.Post) (domain.Post, error) {
	m.nextID++
	post.ID = m.nextID
	m.posts = append(m.posts, post)
	return post, nil
}

func (m *memoryPostRepo) ListVisible(_ context.Context, currentUserID int64) ([]domain.Post, error) {
	var out []domain.Post
	for _, post := range m.posts {
		if domain.CanRead(post, currentUserID) {
			out = append(out, post)
		}
	}
	return out, nil
}

func (m *memoryPostRepo) GetVisibleBySlug(_ context.Context, slug string, currentUserID int64) (domain.Post, error) {
	for _, post := range m.posts {
		if post.Slug == slug && domain.CanRead(post, currentUserID) {
			return post, nil
		}
	}
	return domain.Post{}, domain.ErrNotFound
}

func (m *memoryPostRepo) Update(_ context.Context, post domain.Post) (domain.Post, error) {
	for i, existing := range m.posts {
		if existing.ID == post.ID && existing.AuthorID == post.AuthorID {
			m.posts[i] = post
			return post, nil
		}
	}
	return domain.Post{}, domain.ErrNotFound
}

func (m *memoryPostRepo) Delete(_ context.Context, id int64, authorID int64) error {
	for i, post := range m.posts {
		if post.ID == id && post.AuthorID == authorID {
			m.posts = append(m.posts[:i], m.posts[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *memoryPostRepo) SlugExists(_ context.Context, slug string) (bool, error) {
	for _, post := range m.posts {
		if post.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func TestCreateIgnoresClientAuthorIDAndDefaultsVisibility(t *testing.T) {
	repo := &memoryPostRepo{}
	service := NewPostService(repo)
	current := domain.User{ID: 7, Username: "ana", Role: domain.RoleFamily}

	post, err := service.Create(context.Background(), current, CreatePostInput{
		AuthorID:     99,
		Title:        "Comida familiar",
		BodyMarkdown: "Hoy hubo paella.",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if post.AuthorID != current.ID {
		t.Fatalf("author_id = %d, want %d", post.AuthorID, current.ID)
	}
	if post.Visibility != domain.VisibilityFamily {
		t.Fatalf("visibility = %q, want family", post.Visibility)
	}
}

func TestCreateRejectsInvalidVisibility(t *testing.T) {
	service := NewPostService(&memoryPostRepo{})
	_, err := service.Create(context.Background(), domain.User{ID: 1}, CreatePostInput{
		Title: "Hola", BodyMarkdown: "cuerpo", Visibility: "public",
	})
	if !errors.Is(err, domain.ErrInvalidVisibility) {
		t.Fatalf("got %v, want invalid visibility", err)
	}
}

func TestListAndGetVisibility(t *testing.T) {
	repo := &memoryPostRepo{}
	service := NewPostService(repo)
	ctx := context.Background()
	author := domain.User{ID: 1, Role: domain.RoleFamily}
	other := domain.User{ID: 2, Role: domain.RoleFamily}
	admin := domain.User{ID: 3, Role: domain.RoleAdmin}

	familyPost, err := service.Create(ctx, author, CreatePostInput{Title: "Familiar", BodyMarkdown: "visible", Visibility: "family"})
	if err != nil {
		t.Fatalf("create family: %v", err)
	}
	privatePost, err := service.Create(ctx, author, CreatePostInput{Title: "Diario", BodyMarkdown: "secreto", Visibility: "private"})
	if err != nil {
		t.Fatalf("create private: %v", err)
	}

	authorPosts, err := service.List(ctx, author)
	if err != nil {
		t.Fatalf("list author: %v", err)
	}
	if len(authorPosts) != 2 {
		t.Fatalf("author sees %d posts, want 2", len(authorPosts))
	}

	for _, user := range []domain.User{other, admin} {
		posts, err := service.List(ctx, user)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if len(posts) != 1 || posts[0].Slug != familyPost.Slug {
			t.Fatalf("user %d visible = %+v", user.ID, posts)
		}
		if _, err := service.GetBySlug(ctx, user, familyPost.Slug); err != nil {
			t.Fatalf("user %d should read family post: %v", user.ID, err)
		}
		if _, err := service.GetBySlug(ctx, user, privatePost.Slug); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("private detail for user %d = %v, want not found", user.ID, err)
		}
		if _, err := service.GetBySlug(ctx, user, "missing"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("missing detail for user %d = %v, want not found", user.ID, err)
		}
	}

	if _, err := service.GetBySlug(ctx, author, privatePost.Slug); err != nil {
		t.Fatalf("author should read own private post: %v", err)
	}
}

func TestUpdateAndDeleteAuthorship(t *testing.T) {
	repo := &memoryPostRepo{}
	service := NewPostService(repo)
	ctx := context.Background()
	author := domain.User{ID: 1, Role: domain.RoleFamily}
	other := domain.User{ID: 2, Role: domain.RoleFamily}

	familyPost, err := service.Create(ctx, author, CreatePostInput{Title: "Familiar", BodyMarkdown: "visible", Visibility: "family"})
	if err != nil {
		t.Fatalf("create family: %v", err)
	}
	privatePost, err := service.Create(ctx, author, CreatePostInput{Title: "Diario", BodyMarkdown: "secreto", Visibility: "private"})
	if err != nil {
		t.Fatalf("create private: %v", err)
	}

	updated, err := service.Update(ctx, author, familyPost.Slug, UpdatePostInput{Title: "Familiar", BodyMarkdown: "visible", Visibility: "private"})
	if err != nil {
		t.Fatalf("author family->private: %v", err)
	}
	if updated.Visibility != domain.VisibilityPrivate {
		t.Fatalf("visibility = %q", updated.Visibility)
	}
	if _, err := service.GetBySlug(ctx, other, updated.Slug); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other should not see post after it became private: %v", err)
	}

	restored, err := service.Update(ctx, author, updated.Slug, UpdatePostInput{Title: "Familiar", BodyMarkdown: "visible otra vez", Visibility: "family"})
	if err != nil {
		t.Fatalf("author private->family: %v", err)
	}
	if _, err := service.GetBySlug(ctx, other, restored.Slug); err != nil {
		t.Fatalf("other should see restored family post: %v", err)
	}

	if _, err := service.Update(ctx, other, restored.Slug, UpdatePostInput{Title: "Hack", BodyMarkdown: "no", Visibility: "family"}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("other family edit = %v, want forbidden", err)
	}
	if err := service.Delete(ctx, other, restored.Slug); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("other family delete = %v, want forbidden", err)
	}
	if _, err := service.Update(ctx, other, privatePost.Slug, UpdatePostInput{Title: "Hack", BodyMarkdown: "no", Visibility: "private"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other private edit = %v, want not found", err)
	}
	if err := service.Delete(ctx, other, privatePost.Slug); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other private delete = %v, want not found", err)
	}

	if err := service.Delete(ctx, author, privatePost.Slug); err != nil {
		t.Fatalf("author delete: %v", err)
	}
	if _, err := service.GetBySlug(ctx, author, privatePost.Slug); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted post still visible: %v", err)
	}
}

func TestUniqueSlug(t *testing.T) {
	service := NewPostService(&memoryPostRepo{})
	ctx := context.Background()
	user := domain.User{ID: 1}
	first, err := service.Create(ctx, user, CreatePostInput{Title: "Hola", BodyMarkdown: "uno"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(ctx, user, CreatePostInput{Title: "Hola", BodyMarkdown: "dos"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Slug == second.Slug {
		t.Fatalf("expected unique slugs, both %q", first.Slug)
	}
	if second.Slug != fmt.Sprintf("%s-2", first.Slug) {
		t.Fatalf("second slug = %q", second.Slug)
	}
}
