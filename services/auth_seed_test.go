package services

import (
	"context"
	"path/filepath"
	"testing"

	"carlosapp/domain"
	"carlosapp/infrastructure/auth"
	"carlosapp/infrastructure/db"
)

func TestSeedUsersCreatesFamilyAndAdmin(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.ApplySchema(sqlDB); err != nil {
		t.Fatalf("ApplySchema: %v", err)
	}

	store, err := auth.NewCookieStore("test-session-secret")
	if err != nil {
		t.Fatalf("NewCookieStore: %v", err)
	}
	users := db.NewUserRepo(sqlDB)
	service := NewAuthService(users, store, auth.Hasher{})
	ctx := context.Background()

	if err := service.SeedUsers(ctx, "ana", "family-pass", "luis", "admin-pass"); err != nil {
		t.Fatalf("SeedUsers: %v", err)
	}

	family, err := users.GetByUsername(ctx, "ana")
	if err != nil {
		t.Fatalf("family user missing: %v", err)
	}
	if family.Role != domain.RoleFamily {
		t.Fatalf("family role = %q", family.Role)
	}
	admin, err := users.GetByUsername(ctx, "luis")
	if err != nil {
		t.Fatalf("admin user missing: %v", err)
	}
	if admin.Role != domain.RoleAdmin {
		t.Fatalf("admin role = %q", admin.Role)
	}
}
