package domain

import "fmt"

// validateCells проверяет, что все клетки поля содержат допустимые значения.
func validateCells(field GameField) error {
	for i := 0; i < FieldSize; i++ {
		for j := 0; j < FieldSize; j++ {
			v := field.Field[i][j]
			if v != int(Empty) && v != int(Player) && v != int(Computer) {
				return fmt.Errorf("%w: cell [%d][%d] has invalid value %d", ErrInvalidMove, i, j, v)
			}
		}
	}
	return nil
}

// ValidateMove проверяет переход от сохранённого поля stored к присланному полю sent:
// прошлые ходы не изменены, появился ровно один новый ход со значком mark.
func ValidateMove(stored, sent GameField, mark Cell) error {
	if err := validateCells(sent); err != nil {
		return err
	}

	newMoves := 0
	for i := 0; i < FieldSize; i++ {
		for j := 0; j < FieldSize; j++ {
			old := stored.Field[i][j]
			cur := sent.Field[i][j]

			if old != int(Empty) && old != cur {
				return fmt.Errorf("%w: cell [%d][%d] was %d, but now %d",
					ErrPastMovesChanged, i, j, old, cur)
			}

			if old == int(Empty) && cur != int(Empty) {
				if cur != int(mark) {
					return fmt.Errorf("%w: new move in cell [%d][%d] must be your mark (%d), got %d",
						ErrInvalidMove, i, j, int(mark), cur)
				}
				newMoves++
			}
		}
	}

	if newMoves != 1 {
		return fmt.Errorf("%w: exactly one new move expected, got %d",
			ErrInvalidMove, newMoves)
	}

	return nil
}
