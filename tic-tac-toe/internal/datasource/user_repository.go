package datasource

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tic-tac-toe/internal/domain"
)

// uniqueViolation — код ошибки PostgreSQL о нарушении UNIQUE.
const uniqueViolation = "23505"

// UserRepo — репозиторий пользователей в PostgreSQL.
type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

const createUserQuery = `INSERT INTO users (id, login, password_hash) VALUES ($1, $2, $3)`

// Create сохраняет нового пользователя; если логин занят, возвращает ErrUserExists.
func (r *UserRepo) Create(ctx context.Context, u domain.User) error {
	ds := UserToDatasource(u)

	_, err := r.pool.Exec(ctx, createUserQuery, ds.ID, ds.Login, ds.PasswordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.ErrUserExists
		}
		return fmt.Errorf("create user %q: %w", ds.Login, err)
	}
	return nil
}

const getUserByLoginQuery = `SELECT id::text AS id, login, password_hash FROM users WHERE login = $1`

// GetByLogin ищет пользователя по логину. Нет строки — ErrUserNotFound.
func (r *UserRepo) GetByLogin(ctx context.Context, login string) (domain.User, error) {
	rows, err := r.pool.Query(ctx, getUserByLoginQuery, login)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user %q: %w", login, err)
	}

	ds, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("get user %q: %w", login, err)
	}
	return UserToDomain(ds), nil
}

const getUserByIDQuery = `SELECT id::text AS id, login, password_hash FROM users WHERE id = $1`

// GetByID ищет пользователя по UUID. Нет строки — ErrUserNotFound.
func (r *UserRepo) GetByID(ctx context.Context, id string) (domain.User, error) {
	rows, err := r.pool.Query(ctx, getUserByIDQuery, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user %q: %w", id, err)
	}

	ds, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("get user %q: %w", id, err)
	}
	return UserToDomain(ds), nil
}
