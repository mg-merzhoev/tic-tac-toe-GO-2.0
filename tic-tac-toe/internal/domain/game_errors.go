package domain

import "errors"

var (
	// ErrNotParticipant — пользователь не участвует в этой игре.
	ErrNotParticipant = errors.New("you are not a player of this game")

	// ErrNotYourTurn — сейчас ход другого игрока.
	ErrNotYourTurn = errors.New("not your turn")

	// ErrGameNotStarted — игра ждёт второго игрока.
	ErrGameNotStarted = errors.New("game is waiting for the second player")

	// ErrCannotJoin — к игре нельзя присоединиться.
	ErrCannotJoin = errors.New("cannot join the game")

	// ErrInvalidOpponent — соперник указан неверно.
	ErrInvalidOpponent = errors.New("invalid opponent")
)
