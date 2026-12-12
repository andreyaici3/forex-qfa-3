package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/app"
	authHandler "github.com/andreyaici3/forex-qfa-3/internal/auth/handler"
	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	authRepository "github.com/andreyaici3/forex-qfa-3/internal/auth/repository"
	authService "github.com/andreyaici3/forex-qfa-3/internal/auth/service"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	"github.com/andreyaici3/forex-qfa-3/internal/config"
	"github.com/andreyaici3/forex-qfa-3/internal/database"
	"github.com/andreyaici3/forex-qfa-3/internal/http"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	App        *app.App
	DB         *pgxpool.Pool
	JWTManager *token.JWTManager
	Router     *http.Router
}

func Initialize() (*Container, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	logger, err := logging.New(cfg.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("initialize logger: %w", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := database.NewPostgresPool(ctx, &cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	logger.Info(
		"postgres connection established",
		"max_connections", cfg.Database.MaxConns,
		"min_connections", cfg.Database.MinConns,
	)

	jwtManager, err := token.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("initialize JWT manager: %w", err)
	}

	userRepository := authRepository.NewPostgresUserRepository(db)
	authSvc := authService.NewAuthService(userRepository)
	authMW := authMiddleware.NewAuthMiddleware(jwtManager)

	authHdl := authHandler.NewAuthHandler(
		authSvc,
		jwtManager,
		cfg.JWT.AccessTokenTTL,
	)

	httpRouter := http.NewRouter(
		authHdl,
		authMW,
	)

	engine := httpRouter.Setup()

	application := app.NewApp(logger, engine)
	return &Container{
		App:        application,
		DB:         db,
		JWTManager: jwtManager,
		Router:     httpRouter,
	}, nil
}

func (c *Container) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
}
