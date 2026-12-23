package service

import (
	"context"

	"tic-tac-toe/internal/domain"
)

// UserRepository — контракт хранилища пользователей.
type UserRepository interface {
	Create(ctx context.Context, u domain.User) error // ErrUserExists, если логин занят
	GetByLogin(ctx context.Context, login string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
}
