package db

import (
	"path/filepath"
	"testing"
)

func TestApplySchemaCreatesTablesAndRejectsInvalidVisibility(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := ApplySchema(db); err != nil {
		t.Fatalf("ApplySchema: %v", err)
	}

	for _, table := range []string{"users", "posts"} {
		var name string
		err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
		if err != nil {
			t.Fatalf("table %s missing: %v", table, err)
		}
	}

	_, err = db.Exec(`INSERT INTO users (username, password_hash, role) VALUES ('ana', 'hash', 'family')`)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}

	_, err = db.Exec(`INSERT INTO posts (author_id, title, slug, body_markdown, visibility, created_at, updated_at)
		VALUES (1, 'Hola', 'hola', 'cuerpo', 'public', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	if err == nil {
		t.Fatal("expected CHECK constraint to reject invalid visibility")
	}

	_, err = db.Exec(`INSERT INTO posts (author_id, title, slug, body_markdown, created_at, updated_at)
		VALUES (1, 'Hola', 'hola', 'cuerpo', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatalf("insert default visibility: %v", err)
	}
	var visibility string
	if err := db.QueryRow(`SELECT visibility FROM posts WHERE slug = 'hola'`).Scan(&visibility); err != nil {
		t.Fatalf("select visibility: %v", err)
	}
	if visibility != "family" {
		t.Fatalf("default visibility = %q, want family", visibility)
	}
}
