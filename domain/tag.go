package domain

import (
	"strings"
	"unicode"
)

// NormalizeTag converts a single tag into lowercase kebab-case.
// A leading presentation hash is stripped. Empty results mean the piece is unusable.
func NormalizeTag(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimLeft(s, "#")
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)

	var b strings.Builder
	lastDash := false
	for _, r := range s {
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
	return strings.Trim(b.String(), "-")
}

// ParseTags splits a comma-separated field, normalizes each piece and drops
// empty or duplicate names while preserving first-seen order.
func ParseTags(field string) []string {
	if strings.TrimSpace(field) == "" {
		return nil
	}
	seen := make(map[string]struct{})
	var tags []string
	for _, part := range strings.Split(field, ",") {
		name := NormalizeTag(part)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		tags = append(tags, name)
	}
	return tags
}
