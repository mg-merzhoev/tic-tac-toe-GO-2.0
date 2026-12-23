package web

import "tic-tac-toe/internal/domain"

// ToDomain преобразует тело запроса хода в доменную игру.
// Берутся только id из URL и поле: статус и игроков клиент задавать не может.
func ToDomain(id string, dto GameDTO) domain.Game {
	var field domain.GameField
	for i := 0; i < domain.FieldSize; i++ {
		for j := 0; j < domain.FieldSize; j++ {
			field.Field[i][j] = dto.Field[i][j]
		}
	}

	return domain.Game{
		ID:    id,
		Field: field,
	}
}

// ToDTO преобразует доменную игру в web-DTO для ответа.
func ToDTO(g domain.Game) GameDTO {
	players := make([]PlayerDTO, 0, len(g.Players))
	for _, player := range g.Players {
		players = append(players, PlayerDTO{
			ID:   player.ID,
			Mark: player.Mark.Symbol(),
		})
	}

	return GameDTO{
		ID:       g.ID,
		Status:   string(g.Status),
		PlayerID: g.PlayerID,
		Field:    g.Field.Field,
		Players:  players,
	}
}
