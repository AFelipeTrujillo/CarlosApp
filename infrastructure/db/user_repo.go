package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"carlosapp/domain"
	"carlosapp/infrastructure/db/generated"
)

// UserRepo implements domain.UserRepo with SQLite.
type UserRepo struct {
	queries *generated.Queries
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{queries: generated.New(db)}
}

func (r *UserRepo) Count(ctx context.Context) (int, error) {
	count, err := r.queries.CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return int(count), nil
}

func (r *UserRepo) Create(ctx context.Context, user domain.User) (domain.User, error) {
	row, err := r.queries.CreateUser(ctx, generated.CreateUserParams{
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
		Role:         string(user.Role),
	})
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return mapUser(row), nil
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	row, err := r.queries.GetUserByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by username: %w", err)
	}
	return mapUser(row), nil
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (domain.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return mapUser(row), nil
}

func (r *UserRepo) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	if err := r.queries.UpdateUserPassword(ctx, generated.UpdateUserPasswordParams{
		PasswordHash: passwordHash,
		ID:           id,
	}); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

func mapUser(row generated.User) domain.User {
	return domain.User{
		ID:           row.ID,
		Username:     row.Username,
		PasswordHash: row.PasswordHash,
		Role:         domain.Role(row.Role),
	}
}

var _ domain.UserRepo = (*UserRepo)(nil)
