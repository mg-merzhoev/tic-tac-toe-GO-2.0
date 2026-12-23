package domain

import "fmt"

// GameStatus — состояние игры.
type GameStatus string

const (
	StatusWaiting GameStatus = "waiting_for_players"
	StatusTurn    GameStatus = "player_turn"
	StatusDraw    GameStatus = "draw"
	StatusWon     GameStatus = "player_won"
)

// ComputerID — UUID, под которым в игре участвует компьютер.
const ComputerID = "00000000-0000-0000-0000-000000000000"

// Opponent — с кем создаётся игра.
type Opponent string

const (
	OpponentUser     Opponent = "user"
	OpponentComputer Opponent = "computer"
)

// GamePlayer — участник игры и его значок.
type GamePlayer struct {
	ID   string
	Mark Cell
}

// Game — текущая игра. Players[0] играет крестиками, Players[1] — ноликами.
// PlayerID: для StatusTurn — чей ход, для StatusWon — победитель, иначе пусто.
type Game struct {
	ID       string
	Status   GameStatus
	PlayerID string
	Field    GameField
	Players  [2]GamePlayer
}

// NewGame создаёт игру. Если opponentID пуст, игра ждёт второго игрока.
func NewGame(id, creatorID, opponentID string) Game {
	game := Game{
		ID:    id,
		Field: GameField{},
		Players: [2]GamePlayer{
			{ID: creatorID, Mark: Cross},
			{ID: opponentID, Mark: Nought},
		},
	}

	if opponentID == "" {
		game.Status = StatusWaiting
		return game
	}

	game.Status = StatusTurn
	game.PlayerID = creatorID
	return game
}

// MarkOf возвращает значок пользователя в этой игре.
func (g Game) MarkOf(userID string) (Cell, bool) {
	for _, player := range g.Players {
		if player.ID != "" && player.ID == userID {
			return player.Mark, true
		}
	}
	return Empty, false
}

// PlayerIDByMark возвращает UUID игрока, который играет этим значком.
func (g Game) PlayerIDByMark(mark Cell) string {
	for _, player := range g.Players {
		if player.Mark == mark {
			return player.ID
		}
	}
	return ""
}

// VsComputer сообщает, играет ли второй участник компьютером.
func (g Game) VsComputer() bool {
	return g.Players[1].ID == ComputerID
}

// Finished сообщает, завершена ли игра, по её состоянию.
func (g Game) Finished() bool {
	return g.Status == StatusDraw || g.Status == StatusWon
}

// Join добавляет второго игрока и передаёт ход создателю игры.
func (g *Game) Join(userID string) error {
	if g.Status != StatusWaiting {
		return fmt.Errorf("%w: game is not waiting for players", ErrCannotJoin)
	}
	if g.Players[0].ID == userID {
		return fmt.Errorf("%w: you cannot join your own game", ErrCannotJoin)
	}

	g.Players[1].ID = userID
	g.Status = StatusTurn
	g.PlayerID = g.Players[0].ID
	return nil
}

// UpdateState пересчитывает состояние игры после хода значком moved:
// победа, ничья или ход соперника.
func (g *Game) UpdateState(moved Cell) {
	if winner, ok := Winner(g.Field); ok {
		g.Status = StatusWon
		g.PlayerID = g.PlayerIDByMark(Cell(winner))
		return
	}

	if IsFull(g.Field) {
		g.Status = StatusDraw
		g.PlayerID = ""
		return
	}

	g.Status = StatusTurn
	g.PlayerID = g.PlayerIDByMark(moved.Opposite())
}
