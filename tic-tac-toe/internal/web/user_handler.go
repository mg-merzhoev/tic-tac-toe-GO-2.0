package web

import (
	"net/http"

	"tic-tac-toe/internal/domain"
)

// UserHandler — хендлер информации о пользователях.
type UserHandler struct {
	users domain.UserService
}

func NewUserHandler(users domain.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// Get обрабатывает GET /user/{uuid}: возвращает UUID и логин пользователя.
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("uuid")
	if !uuidRe.MatchString(id) {
		writeError(w, http.StatusBadRequest, "invalid uuid format: "+id)
		return
	}

	user, err := h.users.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, UserDTO{ID: user.ID, Login: user.Login})
}
