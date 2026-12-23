package domain

import "errors"

var (
	ErrGameFinished = errors.New("game is finished")

	ErrInvalidMove = errors.New("invalid move")

	ErrPastMovesChanged = errors.New("past moves changed")

	ErrNoMoves = errors.New("no moves available")

	ErrNotFound = errors.New("invalid ID, Game not exists")
)
