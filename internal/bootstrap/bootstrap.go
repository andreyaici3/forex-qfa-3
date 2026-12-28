package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/app"
	audit "github.com/andreyaici3/forex-qfa-3/internal/audit"
	authHandler "github.com/andreyaici3/forex-qfa-3/internal/auth/handler"
	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	authRepository "github.com/andreyaici3/forex-qfa-3/internal/auth/repository"
	authService "github.com/andreyaici3/forex-qfa-3/internal/auth/service"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	billing "github.com/andreyaici3/forex-qfa-3/internal/billing"
	channelHandler "github.com/andreyaici3/forex-qfa-3/internal/channel/handler"
	channelRepository "github.com/andreyaici3/forex-qfa-3/internal/channel/repository"
	channelService "github.com/andreyaici3/forex-qfa-3/internal/channel/service"
	"github.com/andreyaici3/forex-qfa-3/internal/config"
	"github.com/andreyaici3/forex-qfa-3/internal/database"
	"github.com/andreyaici3/forex-qfa-3/internal/http"
	httpMiddleware "github.com/andreyaici3/forex-qfa-3/internal/http/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	mt5Cipher "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/cipher"
	mt5Handler "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/handler"
	mt5Repository "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/repository"
	mt5Service "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	orchestrator "github.com/andreyaici3/forex-qfa-3/internal/orchestrator"
	runtimeapi "github.com/andreyaici3/forex-qfa-3/internal/runtimeapi"
	signalHandler "github.com/andreyaici3/forex-qfa-3/internal/signal/handler"
	signalRepository "github.com/andreyaici3/forex-qfa-3/internal/signal/repository"
	signalService "github.com/andreyaici3/forex-qfa-3/internal/signal/service"
	subscriptionHandler "github.com/andreyaici3/forex-qfa-3/internal/subscription/handler"
	subscriptionRepository "github.com/andreyaici3/forex-qfa-3/internal/subscription/repository"
	subscriptionService "github.com/andreyaici3/forex-qfa-3/internal/subscription/service"
	tradingRepository "github.com/andreyaici3/forex-qfa-3/internal/trading"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	App        *app.App
	DB         *pgxpool.Pool
	JWTManager *token.JWTManager
	Router     *http.Router
	cancel     context.CancelFunc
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

	if cfg.Database.AutoMigrate {
		if err := database.Migrate(ctx, db); err != nil {
			db.Close()
			return nil, fmt.Errorf("run database migrations: %w", err)
		}

		logger.Info("database migrations applied")
	}

	jwtManager, err := token.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("initialize JWT manager: %w", err)
	}

	userRepository := authRepository.NewPostgresUserRepository(db)
	authSvc := authService.NewAuthService(userRepository)
	authMW := authMiddleware.NewAuthMiddleware(jwtManager, logger)

	authHdl := authHandler.NewAuthHandler(
		authSvc,
		jwtManager,
		cfg.JWT.AccessTokenTTL,
	)

	mt5CipherSvc, err := mt5Cipher.New(cfg.MetaTrader5.CredentialsKey)
	if err != nil {
		return nil, fmt.Errorf("initialize metatrader credential cipher: %w", err)
	}

	accountRepository := mt5Repository.NewPostgresAccountRepository(db)
	bridgeRepository := mt5Repository.NewPostgresBridgeRepository(db)
	accountSvc := mt5Service.NewAccountService(accountRepository, mt5CipherSvc)
	accountHdl := mt5Handler.NewAccountHandler(accountSvc, bridgeRepository)

	strategyRepository := mt5Repository.NewPostgresStrategyRepository(db)
	strategySvc := mt5Service.NewStrategyService(strategyRepository, accountRepository)
	strategyHdl := mt5Handler.NewStrategyHandler(strategySvc)

	bridgeSvc := mt5Service.NewBridgeService(bridgeRepository, accountRepository, mt5CipherSvc)
	bridgeHdl := mt5Handler.NewBridgeHandler(bridgeSvc)

	channelRepo := channelRepository.NewPostgresChannelRepository(db)
	channelSvc := channelService.NewChannelService(channelRepo)
	channelHdl := channelHandler.NewChannelHandler(channelSvc)

	userExistsSvc := subscriptionService.NewUserExistsAdapter(userRepository)
	codeRepo := subscriptionRepository.NewPostgresCodeRepository(db)
	subscriptionRepo := subscriptionRepository.NewPostgresSubscriptionRepository(db)
	subscriptionSvc := subscriptionService.NewSubscriptionService(
		codeRepo,
		subscriptionRepo,
		channelSvc,
		userExistsSvc,
	)
	subscriptionHdl := subscriptionHandler.NewSubscriptionHandler(subscriptionSvc)

	signalRepo := signalRepository.NewPostgresSignalRepository(db)
	signalSvc := signalService.NewSignalService(signalRepo)
	signalHdl := signalHandler.NewSignalHandler(signalSvc, cfg.SignalAllowedChatID)

	workerCtx, workerCancel := context.WithCancel(context.Background())

	execRepo := tradingRepository.NewRepository(db)
	execSvc := tradingRepository.NewService(execRepo, bridgeSvc, strategyRepository, accountRepository, logger)
	execHdl := tradingRepository.NewHandler(execSvc, logger)
	billingSvc := billing.NewService(db)
	billingHdl := billing.NewHandler(billingSvc, logger)
	auditRecorder := audit.NewRecorder(db, logger)
	auditHdl := audit.NewHandler(auditRecorder)
	runtimeHdl := runtimeapi.NewHandler(db, execSvc)
	signalSvc.SetExecutionHook(execSvc)
	go auditRecorder.Start(workerCtx)
	go execSvc.RunWorkers(workerCtx)
	go execSvc.RunWorker(workerCtx)

	orchClient := orchestrator.NewClient(
		cfg.MT5OrchestratorURL,
		cfg.MT5OrchestratorAPIKey,
		cfg.MT5OrchestratorTimeout,
	)
	orchHdl := orchestrator.NewHandler(orchClient, db, accountSvc, bridgeSvc, logger)

	// ALLOWED_ORIGINS is a comma-separated list; empty disables CORS and the
	// middleware logs a warning so misconfiguration is visible.
	cors := httpMiddleware.DefaultCORS(cfg.CORS.AllowedOrigins)

	httpRouter := http.NewRouter(
		authHdl,
		authMW,
		accountHdl,
		strategyHdl,
		bridgeHdl,
		channelHdl,
		subscriptionHdl,
		signalHdl,
		execHdl,
		billingHdl,
		auditHdl,
		runtimeHdl,
		auditRecorder,
		orchHdl,
		cfg.SignalAPIKey,
		logger,
		cors,
	)

	engine := httpRouter.Setup()

	application := app.NewApp(logger, engine)
	return &Container{
		App:        application,
		DB:         db,
		JWTManager: jwtManager,
		Router:     httpRouter,
		cancel:     workerCancel,
	}, nil
}

func (c *Container) Close() {
	if c.cancel != nil {
		c.cancel()
	}
	if c.DB != nil {
		c.DB.Close()
	}
}
