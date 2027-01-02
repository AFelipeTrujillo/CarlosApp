package services

import (
	"context"
	"errors"
	"fmt"
	"reflect"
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
	post.Tags = append([]string(nil), post.Tags...)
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

func (m *memoryPostRepo) ListVisibleByTag(_ context.Context, tagName string, currentUserID int64) ([]domain.Post, error) {
	var out []domain.Post
	for _, post := range m.posts {
		if !domain.CanRead(post, currentUserID) {
			continue
		}
		for _, tag := range post.Tags {
			if tag == tagName {
				out = append(out, post)
				break
			}
		}
	}
	return out, nil
}

func (m *memoryPostRepo) Update(_ context.Context, post domain.Post) (domain.Post, error) {
	for i, existing := range m.posts {
		if existing.ID == post.ID && existing.AuthorID == post.AuthorID {
			post.Tags = append([]string(nil), post.Tags...)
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

func TestCreateAndUpdateTags(t *testing.T) {
	repo := &memoryPostRepo{}
	service := NewPostService(repo)
	ctx := context.Background()
	author := domain.User{ID: 7, Username: "ana", Role: domain.RoleFamily}

	withoutTags, err := service.Create(ctx, author, CreatePostInput{
		AuthorID: 99, Title: "Sin tags", BodyMarkdown: "cuerpo",
	})
	if err != nil {
		t.Fatalf("create without tags: %v", err)
	}
	if withoutTags.AuthorID != author.ID {
		t.Fatalf("author_id = %d, want %d", withoutTags.AuthorID, author.ID)
	}
	if len(withoutTags.Tags) != 0 {
		t.Fatalf("untagged post tags = %#v", withoutTags.Tags)
	}

	created, err := service.Create(ctx, author, CreatePostInput{
		AuthorID: 99, Title: "Viaje", BodyMarkdown: "berlin",
		Tags: "viajes, 2026, berlin",
	})
	if err != nil {
		t.Fatalf("create with tags: %v", err)
	}
	if created.AuthorID != author.ID {
		t.Fatalf("author_id = %d, want %d", created.AuthorID, author.ID)
	}
	if !reflect.DeepEqual(created.Tags, []string{"viajes", "2026", "berlin"}) {
		t.Fatalf("created tags = %#v", created.Tags)
	}

	updated, err := service.Update(ctx, author, created.Slug, UpdatePostInput{
		Title: "Viaje", BodyMarkdown: "berlin", Visibility: "family",
		Tags: "Fin de Semana, berlin",
	})
	if err != nil {
		t.Fatalf("update tags: %v", err)
	}
	if !reflect.DeepEqual(updated.Tags, []string{"fin-de-semana", "berlin"}) {
		t.Fatalf("updated tags = %#v", updated.Tags)
	}
}

func TestListByTagVisibility(t *testing.T) {
	repo := &memoryPostRepo{}
	service := NewPostService(repo)
	ctx := context.Background()
	author := domain.User{ID: 1, Role: domain.RoleFamily}
	other := domain.User{ID: 2, Role: domain.RoleFamily}
	admin := domain.User{ID: 3, Role: domain.RoleAdmin}

	if _, err := service.Create(ctx, author, CreatePostInput{
		Title: "Familiar", BodyMarkdown: "visible", Visibility: "family", Tags: "berlin",
	}); err != nil {
		t.Fatalf("create family: %v", err)
	}
	if _, err := service.Create(ctx, author, CreatePostInput{
		Title: "Diario", BodyMarkdown: "secreto", Visibility: "private", Tags: "berlin, salud",
	}); err != nil {
		t.Fatalf("create private: %v", err)
	}

	authorPosts, err := service.ListByTag(ctx, author, "Berlin")
	if err != nil {
		t.Fatalf("author list: %v", err)
	}
	if len(authorPosts) != 2 {
		t.Fatalf("author tagged posts = %d, want 2", len(authorPosts))
	}

	for _, user := range []domain.User{other, admin} {
		posts, err := service.ListByTag(ctx, user, "berlin")
		if err != nil {
			t.Fatalf("user %d list: %v", user.ID, err)
		}
		if len(posts) != 1 || posts[0].Title != "Familiar" {
			t.Fatalf("user %d tagged posts = %+v", user.ID, posts)
		}
		if _, err := service.ListByTag(ctx, user, "salud"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("private-only tag for user %d = %v, want not found", user.ID, err)
		}
	}

	if _, err := service.ListByTag(ctx, other, "no-existe"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing tag = %v, want not found", err)
	}
	salud, err := service.ListByTag(ctx, author, "salud")
	if err != nil {
		t.Fatalf("author private tag: %v", err)
	}
	if len(salud) != 1 || salud[0].Title != "Diario" {
		t.Fatalf("author salud = %+v", salud)
	}
}

func TestOtherMemberCannotChangeTagsAndOrphanTagIsNotFound(t *testing.T) {
	repo := &memoryPostRepo{}
	service := NewPostService(repo)
	ctx := context.Background()
	author := domain.User{ID: 1, Role: domain.RoleFamily}
	other := domain.User{ID: 2, Role: domain.RoleFamily}

	post, err := service.Create(ctx, author, CreatePostInput{
		Title: "Familiar", BodyMarkdown: "visible", Visibility: "family", Tags: "berlin",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if _, err := service.Update(ctx, other, post.Slug, UpdatePostInput{
		Title: "Familiar", BodyMarkdown: "visible", Visibility: "family", Tags: "hack",
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("other edit tags = %v, want forbidden", err)
	}
	got, err := service.GetBySlug(ctx, author, post.Slug)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if !reflect.DeepEqual(got.Tags, []string{"berlin"}) {
		t.Fatalf("tags changed by other member: %#v", got.Tags)
	}

	temp, err := service.Create(ctx, author, CreatePostInput{
		Title: "Temporal", BodyMarkdown: "uno", Tags: "temporal",
	})
	if err != nil {
		t.Fatalf("create temporal: %v", err)
	}
	if err := service.Delete(ctx, author, temp.Slug); err != nil {
		t.Fatalf("delete temporal: %v", err)
	}
	if _, err := service.ListByTag(ctx, other, "temporal"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("orphan tag = %v, want not found", err)
	}
}
