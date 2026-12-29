package http

import (
	"io"
	"log/slog"
	"net/http"

	auditHandler "github.com/andreyaici3/forex-qfa-3/internal/audit"
	authHandler "github.com/andreyaici3/forex-qfa-3/internal/auth/handler"
	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	authModel "github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	billingHandler "github.com/andreyaici3/forex-qfa-3/internal/billing"
	channelHandler "github.com/andreyaici3/forex-qfa-3/internal/channel/handler"
	httpMiddleware "github.com/andreyaici3/forex-qfa-3/internal/http/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	mt5Handler "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/handler"
	orchestratorHandler "github.com/andreyaici3/forex-qfa-3/internal/orchestrator"
	runtimeHandler "github.com/andreyaici3/forex-qfa-3/internal/runtimeapi"
	signalHandler "github.com/andreyaici3/forex-qfa-3/internal/signal/handler"
	subscriptionHandler "github.com/andreyaici3/forex-qfa-3/internal/subscription/handler"
	tradingHandler "github.com/andreyaici3/forex-qfa-3/internal/trading"
	"github.com/andreyaici3/forex-qfa-3/internal/web"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	authHandler         *authHandler.AuthHandler
	authMiddleware      *authMiddleware.AuthMiddleware
	accountHandler      *mt5Handler.AccountHandler
	strategyHandler     *mt5Handler.StrategyHandler
	bridgeHandler       *mt5Handler.BridgeHandler
	channelHandler      *channelHandler.ChannelHandler
	subscriptionHandler *subscriptionHandler.SubscriptionHandler
	signalHandler       *signalHandler.SignalHandler
	tradingHandler      *tradingHandler.Handler
	billingHandler      *billingHandler.Handler
	auditHandler        *auditHandler.Handler
	runtimeHandler      *runtimeHandler.Handler
	auditRecorder       *auditHandler.Recorder
	orchestratorHandler *orchestratorHandler.Handler
	signalAPIKey        string
	logger              *slog.Logger
	cors                httpMiddleware.CORS
}

func NewRouter(
	authHandler *authHandler.AuthHandler,
	authMiddleware *authMiddleware.AuthMiddleware,
	accountHandler *mt5Handler.AccountHandler,
	strategyHandler *mt5Handler.StrategyHandler,
	bridgeHandler *mt5Handler.BridgeHandler,
	channelHandler *channelHandler.ChannelHandler,
	subscriptionHandler *subscriptionHandler.SubscriptionHandler,
	signalHandler *signalHandler.SignalHandler,
	tradingHandler *tradingHandler.Handler,
	billingHandler *billingHandler.Handler,
	auditHandler *auditHandler.Handler,
	runtimeHandler *runtimeHandler.Handler,
	auditRecorder *auditHandler.Recorder,
	orchestratorHandler *orchestratorHandler.Handler,
	signalAPIKey string,
	logger *slog.Logger,
	cors httpMiddleware.CORS,
) *Router {
	if logger == nil {
		logger = slog.Default()
	}

	cors = cors.Normalize()

	return &Router{
		authHandler:         authHandler,
		authMiddleware:      authMiddleware,
		accountHandler:      accountHandler,
		strategyHandler:     strategyHandler,
		bridgeHandler:       bridgeHandler,
		channelHandler:      channelHandler,
		subscriptionHandler: subscriptionHandler,
		signalHandler:       signalHandler,
		tradingHandler:      tradingHandler,
		billingHandler:      billingHandler,
		auditHandler:        auditHandler,
		runtimeHandler:      runtimeHandler,
		auditRecorder:       auditRecorder,
		orchestratorHandler: orchestratorHandler,
		signalAPIKey:        signalAPIKey,
		logger:              logger,
		cors:                cors,
	}
}

// health godoc
// @Summary Health check
// @Description Returns HTTP 200 when the API process is alive.
// @Tags System
// @Produce json
// @Success 200 {object} response.Envelope
// @Router /health [get]
func (r *Router) health(c *gin.Context) {
	response.Success(c, http.StatusOK, "Application is healthy", nil)
}

func (r *Router) Setup() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	router := gin.New()

	router.Use(
		httpMiddleware.RequestID(r.logger),
		httpMiddleware.CORS(r.cors).Handler(r.logger),
		httpMiddleware.RequestLogger(r.logger),
		httpMiddleware.Gzip(),
		httpMiddleware.Recovery(),
		auditHandler.Middleware(r.auditRecorder),
	)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/health", r.health)

	api := router.Group("/api/v1")
	{
		r.registerAuthRoutes(api)
		r.registerMetaTraderRoutes(api)
		r.registerBridgeRoutes(api)
		r.registerChannelRoutes(api)
		r.registerSubscriptionRoutes(api)
		r.registerSignalRoutes(api)
		r.registerBillingRoutes(api)
		r.registerAdminOpsRoutes(api)
		r.registerOrchestratorRoutes(api)
	}

	// Embedded frontend: serve the SPA for everything not handled above.
	// Unknown /api/* paths still get a JSON 404 from the handler.
	router.NoRoute(web.Handler())

	return router
}

func (r *Router) registerAuthRoutes(api *gin.RouterGroup) {
	auth := api.Group("/auth")
	{
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)

		protected := auth.Group("")
		protected.Use(r.authMiddleware.Authenticate())
		{
			protected.GET("/me", r.authHandler.Me)
		}
	}
}

func (r *Router) registerMetaTraderRoutes(api *gin.RouterGroup) {
	api.GET("/me/license-summary", r.authMiddleware.Authenticate(), r.accountHandler.LicenseSummary)

	adminAccounts := api.Group("/admin/mt5-accounts")
	adminAccounts.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminAccounts.GET("", r.accountHandler.ListAdmin)
		adminAccounts.GET("/:id/positions", r.tradingHandler.AdminListPositions)
		adminAccounts.POST("/:id/license", r.accountHandler.GrantLicense)
		adminAccounts.DELETE("/:id/license", r.accountHandler.RevokeLicense)
	}

	adminBridges := api.Group("/admin/bridges")
	adminBridges.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminBridges.GET("", r.bridgeHandler.ListAll)
	}

	accounts := api.Group("/metatrader/accounts")
	accounts.Use(r.authMiddleware.Authenticate())
	{
		accounts.POST("", r.accountHandler.Create)
		accounts.GET("", r.accountHandler.List)
		accounts.GET("/:id", r.accountHandler.Get)
		accounts.PUT("/:id", r.accountHandler.Update)
		accounts.DELETE("/:id", r.accountHandler.Delete)
		accounts.POST("/:id/strategies", r.strategyHandler.Create)
		accounts.GET("/:id/strategies", r.strategyHandler.List)
	}

	strategies := api.Group("/metatrader/strategies")
	strategies.Use(r.authMiddleware.Authenticate())
	{
		strategies.GET("/:id", r.strategyHandler.Get)
		strategies.PUT("/:id", r.strategyHandler.Update)
		strategies.DELETE("/:id", r.strategyHandler.Delete)
	}

	memberAccounts := api.Group("/me/mt5-accounts")
	memberAccounts.Use(r.authMiddleware.Authenticate())
	{
		memberAccounts.GET("/:id/bridge-health", r.bridgeHandler.MemberHealth)
		memberAccounts.GET("/:id/bridge-account", r.bridgeHandler.MemberAccount)
		memberAccounts.GET("/:id/positions", r.tradingHandler.MemberListPositions)
		memberAccounts.GET("/:id/positions/stream", r.tradingHandler.MemberStreamPositions)
		memberAccounts.POST("/:id/positions/reconcile", r.tradingHandler.MemberReconcilePositions)
		memberAccounts.POST("/:id/bridge-reconcile", r.tradingHandler.MemberReconcileBridgePositions)
	}
}

// registerBridgeRoutes wires the admin-only bridge surface. A bridge belongs
// to one MetaTrader account and carries the connection settings and secrets
// used to reach that account's MT5 bridge instance.
func (r *Router) registerBridgeRoutes(api *gin.RouterGroup) {
	bridges := api.Group("/metatrader/accounts/:id/bridge")
	bridges.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		bridges.POST("", r.bridgeHandler.Create)
		bridges.GET("", r.bridgeHandler.Get)
		bridges.PUT("", r.bridgeHandler.Update)
		bridges.DELETE("", r.bridgeHandler.Delete)
		bridges.POST("/rotate-key", r.bridgeHandler.RotateAPIKey)
		bridges.GET("/env", r.bridgeHandler.DownloadEnv)
		bridges.GET("/status", r.bridgeHandler.CheckStatus)
		bridges.GET("/balance", r.bridgeHandler.CheckBalance)
	}
}

func (r *Router) registerOrchestratorRoutes(api *gin.RouterGroup) {
	if r.orchestratorHandler == nil {
		return
	}

	orch := api.Group("/admin/orchestrator")
	orch.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	r.orchestratorHandler.RegisterRoutes(orch)
}

func (r *Router) registerChannelRoutes(api *gin.RouterGroup) {
	channels := api.Group("/channels")
	channels.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		channels.POST("", r.channelHandler.Create)
		channels.GET("", r.channelHandler.List)
		channels.GET("/:id", r.channelHandler.Get)
		channels.PUT("/:id", r.channelHandler.Update)
		channels.DELETE("/:id", r.channelHandler.Delete)
	}
}

// registerSubscriptionRoutes wires the subscription surface. Redemption and
// the member's own subscription list are open to every authenticated user;
// code management and assignments are admin-only.
func (r *Router) registerSubscriptionRoutes(api *gin.RouterGroup) {
	subscriptions := api.Group("/subscriptions")
	subscriptions.Use(r.authMiddleware.Authenticate())
	{
		subscriptions.POST("/redeem", r.subscriptionHandler.Redeem)
		subscriptions.GET("", r.subscriptionHandler.ListMySubscriptions)
	}

	adminCodes := api.Group("/subscription-codes")
	adminCodes.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminCodes.DELETE("/:id", r.subscriptionHandler.RevokeCode)
	}

	adminChannelSubscriptions := api.Group("/channels/:id/subscriptions")
	adminChannelSubscriptions.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminChannelSubscriptions.POST("", r.subscriptionHandler.Assign)
		adminChannelSubscriptions.GET("", r.subscriptionHandler.ListChannelSubscriptions)
		adminChannelSubscriptions.DELETE("", r.subscriptionHandler.RevokeSubscription)
	}

	adminChannelCodes := api.Group("/channels/:id/codes")
	adminChannelCodes.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminChannelCodes.POST("", r.subscriptionHandler.CreateCode)
		adminChannelCodes.GET("", r.subscriptionHandler.ListCodes)
	}
}

func (r *Router) registerAdminOpsRoutes(api *gin.RouterGroup) {
	if r.auditHandler != nil || r.runtimeHandler != nil {
		admin := api.Group("/admin")
		admin.Use(
			r.authMiddleware.Authenticate(),
			r.authMiddleware.RequireRole(authModel.RoleAdmin),
		)
		if r.auditHandler != nil {
			admin.GET("/audit-logs", r.auditHandler.List)
		}
		if r.runtimeHandler != nil {
			admin.GET("/runtime", r.runtimeHandler.Runtime)
		}
	}
}

// registerBillingRoutes wires license payment requests and admin review.
// No channel invite endpoint is exposed.
func (r *Router) registerBillingRoutes(api *gin.RouterGroup) {
	payments := api.Group("/me/payments")
	payments.Use(r.authMiddleware.Authenticate())
	{
		payments.POST("", r.billingHandler.Create)
		payments.GET("", r.billingHandler.ListMine)
	}

	adminPayments := api.Group("/admin/payments")
	adminPayments.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminPayments.GET("", r.billingHandler.AdminList)
		adminPayments.GET("/:id", r.billingHandler.AdminGet)
		adminPayments.GET("/:id/proof", r.billingHandler.AdminProof)
		adminPayments.POST("/:id/approve", r.billingHandler.Approve)
		adminPayments.POST("/:id/reject", r.billingHandler.Reject)
	}
}

// registerSignalRoutes wires external signal ingestion (X-API-KEY) and
// admin-only signal history reads.
func (r *Router) registerSignalRoutes(api *gin.RouterGroup) {
	api.POST(
		"/signals/ingest",
		httpMiddleware.APIKey("X-API-KEY", r.signalAPIKey),
		r.signalHandler.Ingest,
	)

	adminSignals := api.Group("/admin/signals")
	adminSignals.Use(
		r.authMiddleware.Authenticate(),
		r.authMiddleware.RequireRole(authModel.RoleAdmin),
	)
	{
		adminSignals.GET("", r.signalHandler.List)
		adminSignals.GET("/:id", r.signalHandler.Get)
	}

	memberSignals := api.Group("/me/signals")
	memberSignals.Use(r.authMiddleware.Authenticate())
	{
		memberSignals.GET("", r.signalHandler.ListMine)
		memberSignals.GET("/:id", r.signalHandler.GetMine)
	}
}
