package web

import (
	"encoding/json"
	"net/http"

	"tic-tac-toe/internal/domain"
)

// requireUser возвращает UUID авторизованного пользователя из контекста запроса.
// Если его нет, сам пишет ответ 401 и возвращает ok == false.
func requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return id, true
}

// Create обрабатывает POST /game: создаёт игру с пользователем или с компьютером.
// Тело: {"opponent": "user"} или {"opponent": "computer"}.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var dto CreateGameRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	game, err := h.svc.CreateGame(r.Context(), userID, domain.Opponent(dto.Opponent))
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, ToDTO(game))
}

// Join обрабатывает POST /game/{uuid}/join: присоединяет пользователя к игре.
func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}

	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	game, err := h.svc.JoinGame(r.Context(), userID, id)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ToDTO(game))
}

// Available обрабатывает GET /game/available: возвращает игры, ожидающие второго игрока.
func (h *Handler) Available(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	games, err := h.svc.AvailableGames(r.Context(), userID)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	items := make([]GameDTO, 0, len(games))
	for _, game := range games {
		items = append(items, ToDTO(game))
	}

	writeJSON(w, http.StatusOK, items)
}
