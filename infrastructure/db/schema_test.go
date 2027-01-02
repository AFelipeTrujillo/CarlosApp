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

	for _, table := range []string{"users", "posts", "tags", "post_tags"} {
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

func TestApplySchemaAddsTagTablesToExistingDatabase(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'family'))
);
CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id INTEGER NOT NULL REFERENCES users(id),
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    body_markdown TEXT NOT NULL,
    visibility TEXT NOT NULL DEFAULT 'family' CHECK (visibility IN ('family', 'private')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
INSERT INTO users (username, password_hash, role) VALUES ('ana', 'hash', 'family');
INSERT INTO posts (author_id, title, slug, body_markdown, visibility, created_at, updated_at)
VALUES (1, 'Hola', 'hola', 'cuerpo', 'family', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
`)
	if err != nil {
		t.Fatalf("seed legacy schema: %v", err)
	}

	if err := ApplySchema(db); err != nil {
		t.Fatalf("ApplySchema: %v", err)
	}

	for _, table := range []string{"tags", "post_tags"} {
		var name string
		if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name); err != nil {
			t.Fatalf("table %s missing after upgrade: %v", table, err)
		}
	}

	var slug string
	if err := db.QueryRow(`SELECT slug FROM posts WHERE slug = 'hola'`).Scan(&slug); err != nil {
		t.Fatalf("existing post lost: %v", err)
	}
}
