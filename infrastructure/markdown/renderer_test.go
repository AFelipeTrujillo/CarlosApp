package markdown

import (
	"strings"
	"testing"
)

func TestRenderFormatsSafeMarkdown(t *testing.T) {
	html, err := NewRenderer().Render("# Titulo\n\nUn **parrafo**.")
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(html, "<h1>") || !strings.Contains(html, "<strong>parrafo</strong>") {
		t.Fatalf("unexpected html: %s", html)
	}
}

func TestRenderStripsXSS(t *testing.T) {
	input := "Hola <script>alert(1)</script> <img src=x onerror=alert(1)> [x](javascript:alert(1))"
	html, err := NewRenderer().Render(input)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	lower := strings.ToLower(html)
	if strings.Contains(lower, "<script") || strings.Contains(lower, "onerror") || strings.Contains(lower, "javascript:") {
		t.Fatalf("sanitized html still dangerous: %s", html)
	}
}
