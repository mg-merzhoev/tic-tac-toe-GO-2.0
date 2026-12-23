package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"tic-tac-toe/internal/domain"
)

// ServiceImpl реализует domain.Service.
type ServiceImpl struct {
	repo Repository
	mu   sync.Mutex
}

func NewService(repo Repository) *ServiceImpl {
	return &ServiceImpl{repo: repo}
}

// GetGame возвращает последнее сохранённое состояние игры.
func (s *ServiceImpl) GetGame(ctx context.Context, id string) (domain.Game, error) {
	return s.repo.Get(ctx, id)
}

// CreateGame создаёт игру с пользователем (ждёт второго игрока) или с компьютером.
func (s *ServiceImpl) CreateGame(ctx context.Context, userID string, opponent domain.Opponent) (domain.Game, error) {
	var opponentID string
	switch opponent {
	case domain.OpponentComputer:
		opponentID = domain.ComputerID
	case domain.OpponentUser:
		opponentID = ""
	default:
		return domain.Game{}, fmt.Errorf("%w: must be %q or %q",
			domain.ErrInvalidOpponent, domain.OpponentUser, domain.OpponentComputer)
	}

	game := domain.NewGame(uuid.NewString(), userID, opponentID)
	if err := s.repo.Save(ctx, game); err != nil {
		return domain.Game{}, err
	}
	return game, nil
}

// JoinGame присоединяет пользователя ко второму месту в игре.
func (s *ServiceImpl) JoinGame(ctx context.Context, userID, gameID string) (domain.Game, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	game, err := s.repo.Get(ctx, gameID)
	if err != nil {
		return domain.Game{}, err
	}

	if err := game.Join(userID); err != nil {
		return domain.Game{}, err
	}

	if err := s.repo.Save(ctx, game); err != nil {
		return domain.Game{}, err
	}
	return game, nil
}

// AvailableGames возвращает игры, ожидающие второго игрока, кроме созданных самим пользователем.
func (s *ServiceImpl) AvailableGames(ctx context.Context, userID string) ([]domain.Game, error) {
	return s.repo.ListWaiting(ctx, userID)
}

// Validate проверяет, что пользователь вправе сделать присланный ход.
func (s *ServiceImpl) Validate(ctx context.Context, userID string, game domain.Game) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, _, err := s.validate(ctx, userID, game)
	return err
}

// validate возвращает сохранённую игру и значок пользователя, если ход допустим.
func (s *ServiceImpl) validate(ctx context.Context, userID string, game domain.Game) (domain.Game, domain.Cell, error) {
	stored, err := s.repo.Get(ctx, game.ID)
	if err != nil {
		return domain.Game{}, domain.Empty, err
	}

	mark, ok := stored.MarkOf(userID)
	if !ok {
		return domain.Game{}, domain.Empty, domain.ErrNotParticipant
	}
	if stored.Finished() {
		return domain.Game{}, domain.Empty, domain.ErrGameFinished
	}
	if stored.Status == domain.StatusWaiting {
		return domain.Game{}, domain.Empty, domain.ErrGameNotStarted
	}
	if stored.PlayerID != userID {
		return domain.Game{}, domain.Empty, domain.ErrNotYourTurn
	}

	if err := domain.ValidateMove(stored.Field, game.Field, mark); err != nil {
		return domain.Game{}, domain.Empty, err
	}
	return stored, mark, nil
}

// IsFinished сообщает, окончена ли игра (победа или ничья), по её состоянию.
func (s *ServiceImpl) IsFinished(game domain.Game) (bool, error) {
	return game.Finished(), nil
}

// NextMove применяет ход пользователя, при игре с компьютером делает ответный ход
// и сохраняет игру.
func (s *ServiceImpl) NextMove(ctx context.Context, userID string, game domain.Game) (domain.Game, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored, mark, err := s.validate(ctx, userID, game)
	if err != nil {
		return domain.Game{}, err
	}

	stored.Field = game.Field
	stored.UpdateState(mark)

	if !stored.Finished() && stored.VsComputer() {
		row, col, err := domain.BestMove(stored.Field)
		if err != nil {
			return domain.Game{}, err
		}
		stored.Field.Field[row][col] = int(domain.Nought)
		stored.UpdateState(domain.Nought)
	}

	if err := s.repo.Save(ctx, stored); err != nil {
		return domain.Game{}, err
	}
	return stored, nil
}
