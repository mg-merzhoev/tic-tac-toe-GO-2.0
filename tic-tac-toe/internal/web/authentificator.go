package web

import (
	"context"
	"errors"
	"log"
	"net/http"

	"tic-tac-toe/internal/domain"
)

// userIDKey — ключ UUID пользователя в контексте запроса.
type userIDKey struct{}

// UserAuthenticator защищает эндпоинты от неавторизованных пользователей.
type UserAuthenticator struct {
	auth domain.AuthService
}

func NewUserAuthenticator(auth domain.AuthService) *UserAuthenticator {
	return &UserAuthenticator{auth: auth}
}

// Wrap оборачивает хендлер проверкой авторизации: при неверных данных отвечает 401 и не вызывает хендлер.
func (a *UserAuthenticator) Wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { // реализует http.HandlerFunc. Интерфейс http
		id, err := a.auth.Authorize(r.Context(), r.Header.Get("Authorization"))
		if err != nil {
			writeAuthError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey{}, id)
		next(w, r.WithContext(ctx))
	}
}

// UserIDFromContext возвращает UUID авторизованного пользователя из контекста запроса.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey{}).(string)
	return id, ok
}

// writeAuthError пишет ответ на ошибку авторизации: 401 для неверных данных, 500 для остальных.
func writeAuthError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrInvalidCredentials) {
		w.Header().Set("WWW-Authenticate", `Basic realm="tic-tac-toe"`)
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	log.Printf("auth error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}
