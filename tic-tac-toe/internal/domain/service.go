package domain

import "context"

type Service interface {
	NextMove(ctx context.Context, userID string, game Game) (Game, error) // ход пользователя и, если соперник компьютер, ответный ход
	Validate(ctx context.Context, userID string, game Game) error         // проверить, что игрок вправе ходить и прошлые ходы не изменены
	IsFinished(game Game) (bool, error)                                   // закончилась ли игра (по состоянию)
	GetGame(ctx context.Context, id string) (Game, error)                 // последнее сохранённое состояние игры

	CreateGame(ctx context.Context, userID string, opponent Opponent) (Game, error) // создать игру с пользователем или компьютером
	JoinGame(ctx context.Context, userID, gameID string) (Game, error)              // присоединить пользователя к игре
	AvailableGames(ctx context.Context, userID string) ([]Game, error)              // игры, ожидающие второго игрока
}
