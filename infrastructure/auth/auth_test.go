package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !VerifyPassword(hash, "correct-horse") {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("expected wrong password to fail")
	}
}

func TestCookieStoreRejectsManipulatedToken(t *testing.T) {
	store, err := NewCookieStore("test-session-secret")
	if err != nil {
		t.Fatalf("NewCookieStore: %v", err)
	}
	session, err := store.Create(42)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := store.Get(session.Token)
	if err != nil {
		t.Fatalf("Get valid token: %v", err)
	}
	if got.UserID != 42 {
		t.Fatalf("user id = %d, want 42", got.UserID)
	}

	manipulated := session.Token[:len(session.Token)-2] + "xx"
	if _, err := store.Get(manipulated); err == nil {
		t.Fatal("expected manipulated cookie to be rejected")
	}
}

func TestSessionCookieFlags(t *testing.T) {
	req := httptest.NewRecorder()
	SetSessionCookie(req, "token")
	cookies := req.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if !cookie.HttpOnly {
		t.Fatal("session cookie must be HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want Lax", cookie.SameSite)
	}
}
