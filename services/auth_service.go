package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"carlosapp/domain"
)

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

// AuthService handles login, logout, session checks, and initial user seed.
type AuthService struct {
	users    domain.UserRepo
	sessions domain.SessionStore
	hasher   PasswordHasher
}

func NewAuthService(users domain.UserRepo, sessions domain.SessionStore, hasher PasswordHasher) *AuthService {
	return &AuthService{users: users, sessions: sessions, hasher: hasher}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (domain.Session, error) {
	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return domain.Session{}, domain.ErrUnauthorized
	}
	if !s.hasher.Verify(user.PasswordHash, password) {
		return domain.Session{}, domain.ErrUnauthorized
	}
	return s.sessions.Create(user.ID)
}

func (s *AuthService) CurrentUser(ctx context.Context, token string) (domain.User, error) {
	session, err := s.sessions.Get(token)
	if err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}
	user, err := s.users.GetByID(ctx, session.UserID)
	if err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, nil
}

func (s *AuthService) Logout(token string) error {
	return s.sessions.Delete(token)
}

// SeedUsers creates the initial family and admin users when the database is empty.
func (s *AuthService) SeedUsers(ctx context.Context, familyUsername, familyPassword, adminUsername, adminPassword string) error {
	count, err := s.users.Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if strings.TrimSpace(familyUsername) == "" || familyPassword == "" || strings.TrimSpace(adminUsername) == "" || adminPassword == "" {
		return fmt.Errorf("seed requires SEED_FAMILY_USERNAME, SEED_FAMILY_PASSWORD, SEED_ADMIN_USERNAME and SEED_ADMIN_PASSWORD")
	}

	familyHash, err := s.hasher.Hash(familyPassword)
	if err != nil {
		return err
	}
	adminHash, err := s.hasher.Hash(adminPassword)
	if err != nil {
		return err
	}
	if _, err := s.users.Create(ctx, domain.User{Username: familyUsername, PasswordHash: familyHash, Role: domain.RoleFamily}); err != nil {
		return err
	}
	if _, err := s.users.Create(ctx, domain.User{Username: adminUsername, PasswordHash: adminHash, Role: domain.RoleAdmin}); err != nil {
		return err
	}
	return nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	if strings.TrimSpace(newPassword) == "" {
		return fmt.Errorf("new password is required")
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if !s.hasher.Verify(user.PasswordHash, currentPassword) {
		return domain.ErrUnauthorized
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, userID, hash)
}

func IsUnauthorized(err error) bool {
	return errors.Is(err, domain.ErrUnauthorized)
}
