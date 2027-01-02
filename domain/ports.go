package domain

import "context"

// PostRepo persists posts and applies visibility-aware reads.
// Create and Update persist post.Tags as catalog links. Delete removes those
// links without requiring the tags catalog to be trimmed.
type PostRepo interface {
	Create(ctx context.Context, post Post) (Post, error)
	ListVisible(ctx context.Context, currentUserID int64) ([]Post, error)
	GetVisibleBySlug(ctx context.Context, slug string, currentUserID int64) (Post, error)
	ListVisibleByTag(ctx context.Context, tagName string, currentUserID int64) ([]Post, error)
	Update(ctx context.Context, post Post) (Post, error)
	Delete(ctx context.Context, id int64, authorID int64) error
	SlugExists(ctx context.Context, slug string) (bool, error)
}

// UserRepo loads and stores users.
type UserRepo interface {
	Count(ctx context.Context) (int, error)
	Create(ctx context.Context, user User) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	GetByID(ctx context.Context, id int64) (User, error)
	UpdatePassword(ctx context.Context, id int64, passwordHash string) error
}

// Session is an authenticated browser session.
type Session struct {
	UserID int64
	Token  string
}

// SessionStore creates and validates session tokens.
type SessionStore interface {
	Create(userID int64) (Session, error)
	Get(token string) (Session, error)
	Delete(token string) error
}

// MarkdownRenderer converts Markdown to sanitized HTML.
type MarkdownRenderer interface {
	Render(markdown string) (string, error)
}
