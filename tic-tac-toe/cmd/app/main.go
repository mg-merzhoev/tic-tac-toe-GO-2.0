package main

import (
	"log"
	"os"

	// "tic-tac-toe/internal/di"

	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"tic-tac-toe/internal/datasource"
	"tic-tac-toe/internal/service"
	"tic-tac-toe/internal/web"
)

// defaultDSN — адрес базы по умолчанию; переменная окружения DATABASE_URL имеет приоритет.
const defaultDSN = "postgres://student:student@localhost:5432/tictactoe?sslmode=disable"

func main() {

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = defaultDSN
	}

	// === режим uber/fx ===
	// di.Run(dsn)
	// return nil

	// === ручной режим: раскомментировать этот блок и импорты выше, а блок uber/fx и импорт di закомментировать ===

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // перестает перехватывать указанные сигналы и передает управление ОС(или процессу если точнее) и освобождает внутренние ресурсы

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	pool, err := datasource.NewPool(dbCtx, dsn)
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := datasource.NewRepo(pool)
	svc := service.NewService(repo)
	handler := web.NewHandler(svc)

	userRepo := datasource.NewUserRepo(pool)
	userSvc := service.NewUserService(userRepo)
	authSvc := service.NewAuthService(userSvc)
	authHandler := web.NewAuthHandler(authSvc)
	authenticator := web.NewUserAuthenticator(authSvc)
	//
	userHandler := web.NewUserHandler(userSvc) // этот метод и связку надо разобрать!

	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth/signup", authHandler.SignUp)
	mux.HandleFunc("POST /auth/login", authHandler.SignIn)

	mux.HandleFunc("POST /game", authenticator.Wrap(handler.Create))
	mux.HandleFunc("GET /game/available", authenticator.Wrap(handler.Available))
	mux.HandleFunc("POST /game/{uuid}/join", authenticator.Wrap(handler.Join))
	mux.HandleFunc("POST /game/{uuid}", authenticator.Wrap(handler.Move))
	mux.HandleFunc("GET /game/{uuid}", authenticator.Wrap(handler.Get))

	mux.HandleFunc("GET /user/{uuid}", authenticator.Wrap(userHandler.Get))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Println("listening on :8080")
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:

		return err
	case <-ctx.Done():

		log.Println("shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil

}
