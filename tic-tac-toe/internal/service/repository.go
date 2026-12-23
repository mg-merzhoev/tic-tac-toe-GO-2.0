package service

import (
	"context"

	"tic-tac-toe/internal/domain"
)

// Repository — контракт хранилища игр.
type Repository interface {
	Save(ctx context.Context, g domain.Game) error
	Get(ctx context.Context, id string) (domain.Game, error)
	ListWaiting(ctx context.Context, excludeUserID string) ([]domain.Game, error)
}
