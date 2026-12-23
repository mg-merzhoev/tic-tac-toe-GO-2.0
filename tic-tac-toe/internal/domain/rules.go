package domain

// Winner проверяет, есть ли три в ряд для какого-либо игрока.
// Возвращает значение победителя (Player или Computer) и true, если победа есть.
func Winner(field GameField) (int, bool) {
	if hasLine(field, int(Player)) {
		return int(Player), true
	}
	if hasLine(field, int(Computer)) {
		return int(Computer), true
	}
	return 0, false
}

// IsFull проверяет, заполнено ли поле полностью (нет пустых клеток).
func IsFull(field GameField) bool {
	for i := 0; i < FieldSize; i++ {
		for j := 0; j < FieldSize; j++ {
			if field.Field[i][j] == int(Empty) {
				return false
			}
		}
	}
	return true
}

// hasLine — приватный хелпер: есть ли три в ряд для значения v.
func hasLine(field GameField, v int) bool {
	f := field.Field
	for i := 0; i < FieldSize; i++ {
		if f[i][0] == v && f[i][1] == v && f[i][2] == v {
			return true
		}
		if f[0][i] == v && f[1][i] == v && f[2][i] == v {
			return true
		}
	}
	if f[0][0] == v && f[1][1] == v && f[2][2] == v {
		return true
	}
	if f[0][2] == v && f[1][1] == v && f[2][0] == v {
		return true
	}
	return false
}
