package datasource

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tic-tac-toe/internal/domain"
)

// Repo — репозиторий игр в PostgreSQL.
type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// saveQuery создаёт игру или обновляет её, если игра с таким id уже есть.
const saveQuery = `
INSERT INTO games (id, status, player_id, player_x_id, player_o_id, field)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE
SET status      = EXCLUDED.status,
    player_id   = EXCLUDED.player_id,
    player_x_id = EXCLUDED.player_x_id,
    player_o_id = EXCLUDED.player_o_id,
    field       = EXCLUDED.field`

const gameColumns = `id::text AS id, status, player_id::text AS player_id,
    player_x_id::text AS player_x_id, player_o_id::text AS player_o_id, field`

const getQuery = `SELECT ` + gameColumns + ` FROM games WHERE id = $1`

const listWaitingQuery = `SELECT ` + gameColumns + `
FROM games
WHERE status = $1 AND player_x_id IS DISTINCT FROM $2::uuid
ORDER BY created_at DESC
LIMIT 50`

func (r *Repo) Save(ctx context.Context, g domain.Game) error {
	ds := ToDatasource(g)

	_, err := r.pool.Exec(ctx, saveQuery,
		ds.ID, ds.Status, ds.PlayerID, ds.PlayerXID, ds.PlayerOID, ds.Field)
	if err != nil {
		return fmt.Errorf("save game %s: %w", ds.ID, err)
	}
	return nil
}

func (r *Repo) Get(ctx context.Context, id string) (domain.Game, error) {
	rows, err := r.pool.Query(ctx, getQuery, id)
	if err != nil {
		return domain.Game{}, fmt.Errorf("get game %s: %w", id, err)
	}

	ds, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Game])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Game{}, domain.ErrNotFound
		}
		return domain.Game{}, fmt.Errorf("get game %s: %w", id, err)
	}
	return ToDomain(ds), nil
}

// ListWaiting возвращает игры, ожидающие второго игрока, кроме созданных excludeUserID.
func (r *Repo) ListWaiting(ctx context.Context, excludeUserID string) ([]domain.Game, error) {
	rows, err := r.pool.Query(ctx, listWaitingQuery, string(domain.StatusWaiting), excludeUserID)
	if err != nil {
		return nil, fmt.Errorf("list waiting games: %w", err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[Game])
	if err != nil {
		return nil, fmt.Errorf("list waiting games: %w", err)
	}

	games := make([]domain.Game, 0, len(items))
	for _, item := range items {
		games = append(games, ToDomain(item))
	}
	return games, nil
}
