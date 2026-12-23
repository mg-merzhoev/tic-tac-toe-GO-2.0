package web

import (
	"encoding/json"
	"net/http"

	"tic-tac-toe/internal/domain"
)

// AuthHandler — хендлер регистрации и входа.
type AuthHandler struct {
	auth domain.AuthService
}

func NewAuthHandler(auth domain.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// SignUp обрабатывает POST /auth/signup: регистрирует пользователя по логину и паролю из тела запроса.
func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var dto SignUpRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	ok, err := h.auth.SignUp(r.Context(), ToDomainSignUp(dto))
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, SignUpResponseDTO{Success: ok})
}

// SignIn обрабатывает POST /auth/login: проверяет логин и пароль из заголовка Authorization и возвращает UUID пользователя.
func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	id, err := h.auth.Authorize(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, SignInResponseDTO{ID: id})
}
