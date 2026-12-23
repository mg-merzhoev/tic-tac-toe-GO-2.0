//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"tic-tac-toe/internal/datasource"
	"tic-tac-toe/internal/di"
)

// migrationsGlob — путь к SQL-миграциям относительно папки с тестами.
const migrationsGlob = "../../migrations/*.sql"

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run поднимает базу, применяет миграции, запускает приложение и прогоняет тесты.
func run(m *testing.M) int {
	ctx := context.Background()

	dsn, stop, err := databaseURL(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database:", err)
		return 1
	}
	defer stop()

	pool, err := datasource.NewPool(ctx, dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pool:", err)
		return 1
	}
	defer pool.Close()

	if err := applyMigrations(ctx, pool); err != nil {
		fmt.Fprintln(os.Stderr, "migrations:", err)
		return 1
	}

	handler, err := di.NewRouter(pool)
	if err != nil {
		fmt.Fprintln(os.Stderr, "router:", err)
		return 1
	}

	srv := httptest.NewServer(handler)
	defer srv.Close()

	client = &apiClient{baseURL: srv.URL, http: &http.Client{Timeout: 30 * time.Second}}
	return m.Run()
}

// databaseURL возвращает DSN тестовой базы: из TEST_DATABASE_URL (например, в CI) или из нового контейнера PostgreSQL.
// Postgres пишет строку о готовности дважды (после инициализации и после рестарта), поэтому ждём второе вхождение.
func databaseURL(ctx context.Context) (string, func(), error) {
	if dsn := os.Getenv("TEST_DATABASE_URL"); dsn != "" {
		return dsn, func() {}, nil
	}

	container, err := postgres.Run(ctx, "postgres:16",
		postgres.WithDatabase("tictactoe_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		return "", nil, fmt.Errorf("run postgres container: %w", err)
	}
	stop := func() { _ = container.Terminate(context.Background()) }

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		stop()
		return "", nil, fmt.Errorf("connection string: %w", err)
	}
	return dsn, stop, nil
}

// applyMigrations выполняет все SQL-файлы из папки migrations по порядку имён.
func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	files, err := filepath.Glob(migrationsGlob)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no migrations found by %q", migrationsGlob)
	}
	sort.Strings(files)

	for _, file := range files {
		script, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(script)); err != nil {
			return fmt.Errorf("apply %s: %w", file, err)
		}
	}
	return nil
}
