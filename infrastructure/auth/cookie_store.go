package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"carlosapp/domain"
)

const (
	SessionCookieName = "carlosapp_session"
	sessionTTL        = 7 * 24 * time.Hour
)

// CookieStore issues HMAC-signed session cookies.
type CookieStore struct {
	secret []byte
	now    func() time.Time
}

func NewCookieStore(secret string) (*CookieStore, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, fmt.Errorf("session secret is required")
	}
	return &CookieStore{secret: []byte(secret), now: time.Now}, nil
}

func (s *CookieStore) Create(userID int64) (domain.Session, error) {
	expires := s.now().Add(sessionTTL).Unix()
	payload := fmt.Sprintf("%d.%d", userID, expires)
	token := payload + "." + s.sign(payload)
	return domain.Session{UserID: userID, Token: token}, nil
}

func (s *CookieStore) Get(token string) (domain.Session, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return domain.Session{}, domain.ErrUnauthorized
	}
	payload := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(s.sign(payload))) {
		return domain.Session{}, domain.ErrUnauthorized
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return domain.Session{}, domain.ErrUnauthorized
	}
	expires, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return domain.Session{}, domain.ErrUnauthorized
	}
	if s.now().Unix() > expires {
		return domain.Session{}, domain.ErrUnauthorized
	}
	return domain.Session{UserID: userID, Token: token}, nil
}

func (s *CookieStore) Delete(token string) error {
	return nil
}

func (s *CookieStore) sign(payload string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// SetSessionCookie writes an HttpOnly SameSite=Lax session cookie.
func SetSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

// ClearSessionCookie expires the session cookie.
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

var _ domain.SessionStore = (*CookieStore)(nil)
