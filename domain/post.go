package domain

import (
	"errors"
	"strings"
	"time"
	"unicode"
)

// Visibility controls who can read a post.
type Visibility string

const (
	VisibilityFamily  Visibility = "family"
	VisibilityPrivate Visibility = "private"
)

var (
	ErrInvalidVisibility = errors.New("invalid visibility")
	ErrInvalidPost       = errors.New("invalid post")
	ErrNotFound          = errors.New("not found")
	ErrForbidden         = errors.New("forbidden")
	ErrUnauthorized      = errors.New("unauthorized")
)

// Post is a text entry written by a family member.
type Post struct {
	ID           int64
	AuthorID     int64
	Title        string
	Slug         string
	BodyMarkdown string
	Visibility   Visibility
	Tags         []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NormalizeVisibility returns family when value is empty and rejects unknown values.
func NormalizeVisibility(value string) (Visibility, error) {
	switch strings.TrimSpace(value) {
	case "":
		return VisibilityFamily, nil
	case string(VisibilityFamily):
		return VisibilityFamily, nil
	case string(VisibilityPrivate):
		return VisibilityPrivate, nil
	default:
		return "", ErrInvalidVisibility
	}
}

// CanRead reports whether currentUserID may read post under the v1 visibility rule.
func CanRead(post Post, currentUserID int64) bool {
	if post.Visibility == VisibilityFamily {
		return true
	}
	return post.Visibility == VisibilityPrivate && post.AuthorID == currentUserID
}

// Slugify builds a URL slug from a title.
func Slugify(title string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_':
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		return "post"
	}
	return slug
}

// ValidatePost checks required post fields after visibility has been normalized.
func ValidatePost(title, body string, visibility Visibility) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(body) == "" {
		return ErrInvalidPost
	}
	if visibility != VisibilityFamily && visibility != VisibilityPrivate {
		return ErrInvalidVisibility
	}
	return nil
}
