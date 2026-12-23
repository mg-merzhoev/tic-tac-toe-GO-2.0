package domain

type GameField struct {
	Field [FieldSize][FieldSize]int
}

type Cell int

const FieldSize = 3

const (
	Empty    Cell = 0 // 0
	Player   Cell = 1 // 1
	Computer Cell = 2 // 2
)
