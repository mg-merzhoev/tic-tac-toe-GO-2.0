package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"tic-tac-toe/internal/domain"
)

// UserServiceImpl реализует domain.UserService.
type UserServiceImpl struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserServiceImpl {
	return &UserServiceImpl{repo: repo}
}

// Create валидирует запрос, хеширует пароль, генерирует UUID и сохраняет пользователя.
func (s *UserServiceImpl) Create(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
	if err := req.Validate(); err != nil {
		return domain.User{}, err
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	user := domain.User{
		ID:           uuid.NewString(),
		Login:        req.Login,
		PasswordHash: hash,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// GetByLogin ищет пользователя по логину.
func (s *UserServiceImpl) GetByLogin(ctx context.Context, login string) (domain.User, error) {
	return s.repo.GetByLogin(ctx, login)
}

// GetByID ищет пользователя по UUID; для ComputerID возвращает виртуального пользователя.
func (s *UserServiceImpl) GetByID(ctx context.Context, id string) (domain.User, error) {
	if id == domain.ComputerID {
		return domain.User{ID: domain.ComputerID, Login: "computer"}, nil
	}
	return s.repo.GetByID(ctx, id)
}
