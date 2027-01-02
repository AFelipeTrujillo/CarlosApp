package domain

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseTagsKebabCaseFromSpaces(t *testing.T) {
	got := ParseTags("Fin de Semana")
	want := []string{"fin-de-semana"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseTags = %#v, want %#v", got, want)
	}
}

func TestNormalizeTagHashAndCaseMatch(t *testing.T) {
	if NormalizeTag("#Berlin") != NormalizeTag("berlin") {
		t.Fatalf("#Berlin = %q, berlin = %q", NormalizeTag("#Berlin"), NormalizeTag("berlin"))
	}
	if NormalizeTag("#Berlin") != "berlin" {
		t.Fatalf("got %q, want berlin", NormalizeTag("#Berlin"))
	}
}

func TestParseTagsDropsEmptyAndDuplicatePieces(t *testing.T) {
	got := ParseTags("viajes, , #viajes, ###")
	want := []string{"viajes"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseTags = %#v, want %#v", got, want)
	}
}

func TestParseTagsKeepsUnicodeLettersAndDigits(t *testing.T) {
	got := ParseTags("Año, 2026")
	want := []string{"año", "2026"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseTags = %#v, want %#v", got, want)
	}
}

func TestParseTagsDropsHTMLMarkup(t *testing.T) {
	fields := []string{
		`<script>alert(1)</script>`,
		`<img src=x onerror=alert(1)>`,
		`viajes, <script>alert(1)</script>, onclick=alert(1)`,
		`###`,
	}
	for _, field := range fields {
		for _, tag := range ParseTags(field) {
			if tag == "" || tag != NormalizeTag(tag) {
				t.Fatalf("tag %q from %q is not kebab-case", tag, field)
			}
			if strings.ContainsAny(tag, "<>\"'=") {
				t.Fatalf("tag %q from %q still has markup", tag, field)
			}
		}
	}
}
