package web

// PlayerDTO — участник игры и его значок ("X" или "O"). Пустой id — место ещё свободно.
type PlayerDTO struct {
	ID   string `json:"id,omitempty"`
	Mark string `json:"mark"`
}

// GameDTO — тело запроса хода и ответа с состоянием игры.
// При ходе используется только поле field.
type GameDTO struct {
	ID       string      `json:"id,omitempty"`
	Status   string      `json:"status,omitempty"`
	PlayerID string      `json:"player_id,omitempty"`
	Field    [3][3]int   `json:"field"`
	Players  []PlayerDTO `json:"players,omitempty"`
}

// CreateGameRequestDTO — тело запроса POST /game.
type CreateGameRequestDTO struct {
	Opponent string `json:"opponent"`
}

// ErrorDTO — тело ответа при ошибке.
type ErrorDTO struct {
	Error string `json:"error"`
}

// GameFinishedDTO — ответ 409 для завершённой игры: ошибка и итоговое состояние игры.
type GameFinishedDTO struct {
	Error string `json:"error"`
	GameDTO
}
