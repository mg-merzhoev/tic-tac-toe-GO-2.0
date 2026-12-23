package domain

const (
	scoreWin = 10
	scoreInf = 100
)

func BestMove(field GameField) (int, int, error) {
	bestScore := -scoreInf
	bestRow, bestCol := -1, -1

	for i := 0; i < FieldSize; i++ {
		for j := 0; j < FieldSize; j++ {
			if field.Field[i][j] != int(Empty) {
				continue
			}

			field.Field[i][j] = int(Computer)
			score := minimax(field, false, 1)
			field.Field[i][j] = int(Empty)

			if score > bestScore {
				bestScore = score
				bestRow, bestCol = i, j
			}
		}
	}

	if bestRow == -1 {
		return 0, 0, ErrNoMoves
	}
	return bestRow, bestCol, nil
}

func minimax(field GameField, isMaximizing bool, depth int) int {

	if winner, ok := Winner(field); ok {
		if winner == int(Computer) {
			return scoreWin - depth
		}
		return depth - scoreWin
	}
	if IsFull(field) {
		return 0
	}

	if isMaximizing {
		best := -scoreInf
		for i := 0; i < FieldSize; i++ {
			for j := 0; j < FieldSize; j++ {
				if field.Field[i][j] != int(Empty) {
					continue
				}
				field.Field[i][j] = int(Computer)
				score := minimax(field, false, depth+1)
				field.Field[i][j] = int(Empty)
				if score > best {
					best = score
				}
			}
		}
		return best
	}

	best := scoreInf
	for i := 0; i < FieldSize; i++ {
		for j := 0; j < FieldSize; j++ {
			if field.Field[i][j] != int(Empty) {
				continue
			}
			field.Field[i][j] = int(Player)
			score := minimax(field, true, depth+1)
			field.Field[i][j] = int(Empty)
			if score < best {
				best = score
			}
		}
	}
	return best
}
