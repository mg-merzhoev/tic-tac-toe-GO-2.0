package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"tic-tac-toe/internal/domain"
)

// dummyHash — фиктивный bcrypt-хеш для сравнения, когда логина нет.
const dummyHash = "$2a$10$gyLLbyo51vyRwn8bwqjjtOaFBwuNJcFasJdaw9DRM3J9o49FQ.PcC"

// AuthServiceImpl реализует domain.AuthService и использует UserService.
type AuthServiceImpl struct {
	users domain.UserService
}

func NewAuthService(users domain.UserService) *AuthServiceImpl {
	return &AuthServiceImpl{users: users}
}

// SignUp регистрирует пользователя и возвращает факт успеха.
func (s *AuthServiceImpl) SignUp(ctx context.Context, req domain.SignUpRequest) (bool, error) {
	if _, err := s.users.Create(ctx, req); err != nil {
		return false, err
	}
	return true, nil
}

// Authorize разбирает заголовок, находит пользователя, проверяет пароль
// и возвращает UUID пользователя.
func (s *AuthServiceImpl) Authorize(ctx context.Context, header string) (string, error) {
	login, password, ok := parseAuthHeader(header)
	if !ok {
		return "", fmt.Errorf("%w: expected header Authorization: Basic base64(login:password)",
			domain.ErrInvalidCredentials)
	}

	errWrong := fmt.Errorf("%w: wrong login or password", domain.ErrInvalidCredentials)

	user, err := s.users.GetByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			checkPassword(dummyHash, password)
			return "", errWrong
		}
		return "", err
	}

	if !checkPassword(user.PasswordHash, password) {
		return "", errWrong
	}
	return user.ID, nil
}

// parseAuthHeader достаёт логин и пароль из значения base64(login:password); префикс "Basic " необязателен.
func parseAuthHeader(header string) (login, password string, ok bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", "", false
	}

	const prefix = "Basic "
	if len(header) >= len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		header = strings.TrimSpace(header[len(prefix):])
	}

	raw, err := base64.StdEncoding.DecodeString(header)
	if err != nil {
		return "", "", false
	}

	l, p, found := strings.Cut(string(raw), ":")
	if !found || l == "" || p == "" {
		return "", "", false
	}
	return l, p, true
}
