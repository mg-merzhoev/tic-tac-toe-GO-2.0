package domain

import "context"

// User — пользователь системы; PasswordHash — bcrypt-хеш пароля.
type User struct {
	ID           string
	Login        string
	PasswordHash string
}

// SignUpRequest — логин и пароль для регистрации.
type SignUpRequest struct {
	Login    string
	Password string
}

// UserService — работа с пользователями (создание и поиск).
type UserService interface {
	// Create валидирует запрос, хеширует пароль и сохраняет пользователя.
	// Ошибки: ErrInvalidLogin, ErrInvalidPassword, ErrUserExists.
	Create(ctx context.Context, req SignUpRequest) (User, error)

	// GetByLogin ищет пользователя по логину. Если нет — ErrUserNotFound.
	GetByLogin(ctx context.Context, login string) (User, error)

	// GetByID ищет пользователя по UUID. Если нет — ErrUserNotFound.
	GetByID(ctx context.Context, id string) (User, error)
}

// AuthService — регистрация и авторизация. Использует UserService.
type AuthService interface {
	// SignUp регистрирует пользователя и возвращает факт успеха.
	SignUp(ctx context.Context, req SignUpRequest) (bool, error)

	// Authorize принимает значение заголовка Authorization
	// (base64(login:password), допускается префикс "Basic ")
	// и возвращает UUID пользователя. При неверных данных — ErrInvalidCredentials.
	Authorize(ctx context.Context, header string) (string, error)
}
