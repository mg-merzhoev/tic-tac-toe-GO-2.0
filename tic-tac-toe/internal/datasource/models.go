package datasource

const FieldSize = 3

// GameField — поле игры, хранится в колонке JSONB.
type GameField struct {
	Cells [FieldSize][FieldSize]int `json:"cells"`
}

// Game — строка таблицы games. Пустые UUID хранятся как NULL.
type Game struct {
	ID        string    `db:"id"`
	Status    string    `db:"status"`
	PlayerID  *string   `db:"player_id"`
	PlayerXID *string   `db:"player_x_id"`
	PlayerOID *string   `db:"player_o_id"`
	Field     GameField `db:"field"`
}
