package web

// UserDTO — публичная информация о пользователе.
type UserDTO struct {
	ID    string `json:"id"`
	Login string `json:"login"`
}
