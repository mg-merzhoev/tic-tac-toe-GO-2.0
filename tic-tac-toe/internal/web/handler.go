package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"tic-tac-toe/internal/domain"
)

// maxBodyBytes — максимальный размер тела запроса.
const maxBodyBytes = 1 << 20

// uuidRe — формат UUID, который должен быть у id игры.
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Handler struct {
	svc domain.Service
}

func NewHandler(svc domain.Service) *Handler {
	return &Handler{svc: svc}
}

// gameID достаёт и валидирует {uuid} из пути.
// При ошибке сам пишет ответ и возвращает ok == false.
func gameID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("uuid")
	if id == "" {
		writeError(w, http.StatusBadRequest, "uuid is required")
		return "", false
	}
	if !uuidRe.MatchString(id) {
		writeError(w, http.StatusBadRequest, "invalid uuid format: "+id)
		return "", false
	}
	return id, true
}

// Move обрабатывает POST /game/{uuid}: принимает поле с ходом авторизованного игрока
// и возвращает обновлённую игру (при игре с компьютером — с его ответным ходом).
func (h *Handler) Move(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}

	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var dto GameDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	game := ToDomain(id, dto)
	ctx := r.Context()

	if err := h.svc.Validate(ctx, userID, game); err != nil {
		h.writeMoveError(w, r, id, err)
		return
	}

	updated, err := h.svc.NextMove(ctx, userID, game)
	if err != nil {
		h.writeMoveError(w, r, id, err)
		return
	}

	writeJSON(w, http.StatusOK, ToDTO(updated))
}

// writeMoveError пишет ответ на ошибку хода; для завершённой игры добавляет итоговое состояние.
func (h *Handler) writeMoveError(w http.ResponseWriter, r *http.Request, id string, err error) {
	if errors.Is(err, domain.ErrGameFinished) {
		if game, getErr := h.svc.GetGame(r.Context(), id); getErr == nil {
			writeJSON(w, http.StatusConflict, GameFinishedDTO{
				Error:   err.Error(),
				GameDTO: ToDTO(game),
			})
			return
		}
	}

	writeError(w, statusForError(err), err.Error())
}

// Get обрабатывает GET /game/{uuid}: возвращает последнее сохранённое состояние игры.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}

	game, err := h.svc.GetGame(r.Context(), id)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ToDTO(game))
}

// statusForError сопоставляет доменную ошибку HTTP-статусу.
func statusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound),
		errors.Is(err, domain.ErrUserNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrNotParticipant):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrGameFinished),
		errors.Is(err, domain.ErrNotYourTurn),
		errors.Is(err, domain.ErrGameNotStarted),
		errors.Is(err, domain.ErrCannotJoin),
		errors.Is(err, domain.ErrUserExists):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrPastMovesChanged),
		errors.Is(err, domain.ErrInvalidMove),
		errors.Is(err, domain.ErrNoMoves),
		errors.Is(err, domain.ErrInvalidOpponent),
		errors.Is(err, domain.ErrInvalidLogin),
		errors.Is(err, domain.ErrInvalidPassword):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorDTO{Error: msg})
}
