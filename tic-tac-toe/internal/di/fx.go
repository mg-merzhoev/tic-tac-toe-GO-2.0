package di

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"tic-tac-toe/internal/datasource"
	"tic-tac-toe/internal/domain"
	"tic-tac-toe/internal/service"
	"tic-tac-toe/internal/web"
)

const (
	listenAddr        = ":8080"
	dbTimeout         = 5 * time.Second
	readHeaderTimeout = 5 * time.Second
)

// Config — настройки приложения, которые fx передаёт в конструкторы.
type Config struct {
	DSN  string
	Addr string
}

// logicModule описывает граф зависимостей от репозиториев до роутера; пул соединений приходит снаружи.
var logicModule = fx.Options(
	fx.Provide(
		fx.Annotate(datasource.NewRepo, fx.As(new(service.Repository))),
		fx.Annotate(service.NewService, fx.As(new(domain.Service))),

		fx.Annotate(datasource.NewUserRepo, fx.As(new(service.UserRepository))),
		fx.Annotate(service.NewUserService, fx.As(new(domain.UserService))),
		fx.Annotate(service.NewAuthService, fx.As(new(domain.AuthService))),

		web.NewHandler,
		web.NewAuthHandler,
		web.NewUserHandler,
		web.NewUserAuthenticator,

		newMux,
	),
)

// Module — полный граф приложения: пул соединений, логика и HTTP-сервер.
func Module(dsn string) fx.Option {
	return fx.Options(
		fx.Supply(Config{DSN: dsn, Addr: listenAddr}),
		fx.Provide(newPool, newServer),
		logicModule,
		fx.Invoke(func(*http.Server) {}),
	)
}

// Run запускает приложение через uber/fx и блокируется до сигнала остановки.
// При ошибке запуска fx пишет её в лог и завершает процесс с кодом 1.
func Run(dsn string) {
	fx.New(Module(dsn)).Run()
}

// NewRouter собирает роутер через граф fx поверх готового пула соединений, не запуская сервер (нужен тестам).
func NewRouter(pool *pgxpool.Pool) (http.Handler, error) {
	var handler http.Handler

	app := fx.New(
		fx.NopLogger,
		fx.Supply(pool),
		logicModule,
		fx.Populate(&handler),
	)
	if err := app.Err(); err != nil {
		return nil, err
	}
	return handler, nil
}

// newPool создаёт единственный на приложение пул соединений и закрывает его при остановке.
// Хуки остановки вызываются в обратном порядке: сначала сервер, потом пул.
func newPool(lc fx.Lifecycle, cfg Config) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	pool, err := datasource.NewPool(ctx, cfg.DSN)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(context.Context) error {
			pool.Close()
			return nil
		},
	})
	return pool, nil
}

// newServer создаёт HTTP-сервер и привязывает его запуск и остановку к жизненному циклу fx.
func newServer(lc fx.Lifecycle, sd fx.Shutdowner, cfg Config, handler http.Handler) *http.Server {
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	lc.Append(fx.Hook{
		// Listen вызывается здесь, а не в горутине: так ошибка занятого порта вернётся из запуска приложения.
		OnStart: func(context.Context) error {
			ln, err := net.Listen("tcp", srv.Addr)
			if err != nil {
				return err
			}

			log.Printf("listening on %s", srv.Addr)
			go func() {
				if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("http server: %v", err)
					_ = sd.Shutdown(fx.ExitCode(1))
				}
			}()
			return nil
		},
		OnStop: srv.Shutdown,
	})
	return srv
}

// newMux регистрирует все маршруты приложения.
func newMux(
	handler *web.Handler,
	authHandler *web.AuthHandler,
	userHandler *web.UserHandler,
	authenticator *web.UserAuthenticator,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth/signup", authHandler.SignUp)
	mux.HandleFunc("POST /auth/login", authHandler.SignIn)

	mux.HandleFunc("POST /game", authenticator.Wrap(handler.Create))
	mux.HandleFunc("GET /game/available", authenticator.Wrap(handler.Available))
	mux.HandleFunc("POST /game/{uuid}/join", authenticator.Wrap(handler.Join))
	mux.HandleFunc("POST /game/{uuid}", authenticator.Wrap(handler.Move))
	mux.HandleFunc("GET /game/{uuid}", authenticator.Wrap(handler.Get))

	mux.HandleFunc("GET /user/{uuid}", authenticator.Wrap(userHandler.Get))

	return mux
}
