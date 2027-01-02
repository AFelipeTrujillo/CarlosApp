package db

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"carlosapp/domain"
)

func TestPostRepoVisibilityForTwoAuthors(t *testing.T) {
	sqlDB, err := Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := ApplySchema(sqlDB); err != nil {
		t.Fatalf("ApplySchema: %v", err)
	}

	ctx := context.Background()
	users := NewUserRepo(sqlDB)
	ana, err := users.Create(ctx, domain.User{Username: "ana", PasswordHash: "hash", Role: domain.RoleFamily})
	if err != nil {
		t.Fatalf("create ana: %v", err)
	}
	luis, err := users.Create(ctx, domain.User{Username: "luis", PasswordHash: "hash", Role: domain.RoleAdmin})
	if err != nil {
		t.Fatalf("create luis: %v", err)
	}

	repo := NewPostRepo(sqlDB)
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	familyPost, err := repo.Create(ctx, domain.Post{
		AuthorID: ana.ID, Title: "Comida", Slug: "comida", BodyMarkdown: "paella",
		Visibility: domain.VisibilityFamily, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("create family post: %v", err)
	}
	privatePost, err := repo.Create(ctx, domain.Post{
		AuthorID: ana.ID, Title: "Diario", Slug: "diario", BodyMarkdown: "secreto",
		Visibility: domain.VisibilityPrivate, CreatedAt: now.Add(time.Minute), UpdatedAt: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("create private post: %v", err)
	}

	anaPosts, err := repo.ListVisible(ctx, ana.ID)
	if err != nil {
		t.Fatalf("list ana: %v", err)
	}
	if len(anaPosts) != 2 {
		t.Fatalf("ana sees %d posts, want 2", len(anaPosts))
	}

	luisPosts, err := repo.ListVisible(ctx, luis.ID)
	if err != nil {
		t.Fatalf("list luis: %v", err)
	}
	if len(luisPosts) != 1 || luisPosts[0].Slug != familyPost.Slug {
		t.Fatalf("luis visible posts = %+v, want only family post", luisPosts)
	}

	if _, err := repo.GetVisibleBySlug(ctx, familyPost.Slug, luis.ID); err != nil {
		t.Fatalf("luis should read family post: %v", err)
	}
	if _, err := repo.GetVisibleBySlug(ctx, privatePost.Slug, ana.ID); err != nil {
		t.Fatalf("ana should read own private post: %v", err)
	}
	if _, err := repo.GetVisibleBySlug(ctx, privatePost.Slug, luis.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("luis private detail error = %v, want not found", err)
	}
}

func TestPostRepoTagsReuseDeleteAndVisibility(t *testing.T) {
	sqlDB, err := Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := ApplySchema(sqlDB); err != nil {
		t.Fatalf("ApplySchema: %v", err)
	}

	ctx := context.Background()
	users := NewUserRepo(sqlDB)
	ana, err := users.Create(ctx, domain.User{Username: "ana", PasswordHash: "hash", Role: domain.RoleFamily})
	if err != nil {
		t.Fatalf("create ana: %v", err)
	}
	luis, err := users.Create(ctx, domain.User{Username: "luis", PasswordHash: "hash", Role: domain.RoleAdmin})
	if err != nil {
		t.Fatalf("create luis: %v", err)
	}

	repo := NewPostRepo(sqlDB)
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	first, err := repo.Create(ctx, domain.Post{
		AuthorID: ana.ID, Title: "Viaje", Slug: "viaje", BodyMarkdown: "berlin",
		Visibility: domain.VisibilityFamily, Tags: []string{"berlin", "viajes"},
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	second, err := repo.Create(ctx, domain.Post{
		AuthorID: luis.ID, Title: "Museo", Slug: "museo", BodyMarkdown: "isla",
		Visibility: domain.VisibilityFamily, Tags: []string{"berlin"},
		CreatedAt: now.Add(time.Minute), UpdatedAt: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	privatePost, err := repo.Create(ctx, domain.Post{
		AuthorID: ana.ID, Title: "Diario", Slug: "diario", BodyMarkdown: "secreto",
		Visibility: domain.VisibilityPrivate, Tags: []string{"berlin", "salud"},
		CreatedAt: now.Add(2 * time.Minute), UpdatedAt: now.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create private: %v", err)
	}

	var tagCount int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM tags WHERE name = 'berlin'`).Scan(&tagCount); err != nil {
		t.Fatalf("count berlin: %v", err)
	}
	if tagCount != 1 {
		t.Fatalf("berlin catalog rows = %d, want 1", tagCount)
	}

	loaded, err := repo.GetVisibleBySlug(ctx, first.Slug, ana.ID)
	if err != nil {
		t.Fatalf("get first: %v", err)
	}
	if !reflect.DeepEqual(loaded.Tags, []string{"berlin", "viajes"}) {
		t.Fatalf("first tags = %#v", loaded.Tags)
	}

	anaTagged, err := repo.ListVisibleByTag(ctx, "berlin", ana.ID)
	if err != nil {
		t.Fatalf("list ana berlin: %v", err)
	}
	if len(anaTagged) != 3 {
		t.Fatalf("ana berlin posts = %d, want 3", len(anaTagged))
	}

	luisTagged, err := repo.ListVisibleByTag(ctx, "berlin", luis.ID)
	if err != nil {
		t.Fatalf("list luis berlin: %v", err)
	}
	if len(luisTagged) != 2 {
		t.Fatalf("luis berlin posts = %+v, want family posts only", luisTagged)
	}
	for _, post := range luisTagged {
		if post.ID == privatePost.ID || post.Visibility == domain.VisibilityPrivate {
			t.Fatalf("list by tag leaked private post: %+v", post)
		}
	}

	if err := repo.Delete(ctx, first.ID, ana.ID); err != nil {
		t.Fatalf("delete first: %v", err)
	}
	afterDelete, err := repo.ListVisibleByTag(ctx, "berlin", luis.ID)
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if len(afterDelete) != 1 || afterDelete[0].ID != second.ID {
		t.Fatalf("shared tag after delete = %+v", afterDelete)
	}
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM tags WHERE name = 'berlin'`).Scan(&tagCount); err != nil {
		t.Fatalf("count berlin after delete: %v", err)
	}
	if tagCount != 1 {
		t.Fatalf("catalog trimmed berlin: count = %d", tagCount)
	}
}
