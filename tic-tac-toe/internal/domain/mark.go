package domain

// Cross и Nought — значки игроков. Крестик принадлежит создателю игры и ходит первым.
const (
	Cross  = Player
	Nought = Computer
)

// Opposite возвращает значок соперника.
func (c Cell) Opposite() Cell {
	if c == Cross {
		return Nought
	}
	return Cross
}

// Symbol возвращает значок в виде строки: "X" или "O".
func (c Cell) Symbol() string {
	switch c {
	case Cross:
		return "X"
	case Nought:
		return "O"
	default:
		return ""
	}
}
