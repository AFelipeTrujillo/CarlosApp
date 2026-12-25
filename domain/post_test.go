package domain

import "testing"

func TestNormalizeVisibilityEmptyDefaultsToFamily(t *testing.T) {
	got, err := NormalizeVisibility("")
	if err != nil {
		t.Fatalf("NormalizeVisibility empty: %v", err)
	}
	if got != VisibilityFamily {
		t.Fatalf("got %q, want %q", got, VisibilityFamily)
	}
}

func TestNormalizeVisibilityAcceptsKnownValues(t *testing.T) {
	for _, value := range []string{"family", "private", " family "} {
		got, err := NormalizeVisibility(value)
		if err != nil {
			t.Fatalf("NormalizeVisibility(%q): %v", value, err)
		}
		if value == "private" && got != VisibilityPrivate {
			t.Fatalf("got %q, want private", got)
		}
		if value != "private" && got != VisibilityFamily {
			t.Fatalf("got %q, want family", got)
		}
	}
}

func TestNormalizeVisibilityRejectsUnknownValue(t *testing.T) {
	_, err := NormalizeVisibility("public")
	if err != ErrInvalidVisibility {
		t.Fatalf("got %v, want %v", err, ErrInvalidVisibility)
	}
}

func TestCanReadVisibilityRules(t *testing.T) {
	familyPost := Post{AuthorID: 1, Visibility: VisibilityFamily}
	privatePost := Post{AuthorID: 1, Visibility: VisibilityPrivate}

	if !CanRead(familyPost, 2) {
		t.Fatal("family post should be readable by another member")
	}
	if !CanRead(privatePost, 1) {
		t.Fatal("author should read own private post")
	}
	if CanRead(privatePost, 2) {
		t.Fatal("other member must not read a private post")
	}
}
