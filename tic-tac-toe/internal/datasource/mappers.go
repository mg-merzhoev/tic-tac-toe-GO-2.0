package datasource

import "tic-tac-toe/internal/domain"

func ToDatasource(g domain.Game) Game {
	return Game{
		ID:        g.ID,
		Status:    string(g.Status),
		PlayerID:  nullable(g.PlayerID),
		PlayerXID: nullable(g.Players[0].ID),
		PlayerOID: nullable(g.Players[1].ID),
		Field: GameField{
			Cells: g.Field.Field,
		},
	}
}

func ToDomain(g Game) domain.Game {
	return domain.Game{
		ID:       g.ID,
		Status:   domain.GameStatus(g.Status),
		PlayerID: fromNullable(g.PlayerID),
		Field: domain.GameField{
			Field: g.Field.Cells,
		},
		Players: [2]domain.GamePlayer{
			{ID: fromNullable(g.PlayerXID), Mark: domain.Cross},
			{ID: fromNullable(g.PlayerOID), Mark: domain.Nought},
		},
	}
}

// nullable превращает пустую строку в NULL.
func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// fromNullable превращает NULL в пустую строку.
func fromNullable(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
