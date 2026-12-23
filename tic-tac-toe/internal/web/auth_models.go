package web

// SignUpRequestDTO — тело запроса POST /auth/signup.
type SignUpRequestDTO struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// SignUpResponseDTO — ответ на успешную регистрацию.
type SignUpResponseDTO struct {
	Success bool `json:"success"`
}

// SignInResponseDTO — ответ на успешный вход: UUID пользователя.
type SignInResponseDTO struct {
	ID string `json:"id"`
}
