package http

import (
	"io"
	"log/slog"
	"net/http"

	authHandler "github.com/andreyaici3/forex-qfa-3/internal/auth/handler"
	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	authModel "github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	channelHandler "github.com/andreyaici3/forex-qfa-3/internal/channel/handler"
	httpMiddleware "github.com/andreyaici3/forex-qfa-3/internal/http/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	mt5Handler "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/handler"
	subscriptionHandler "github.com/andreyaici3/forex-qfa-3/internal/subscription/handler"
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
		logger:              logger,
		cors:                cors,
	}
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
		httpMiddleware.Recovery(),
	)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "Application is healthy", nil)
	})

	api := router.Group("/api/v1")
	{
		r.registerAuthRoutes(api)
		r.registerMetaTraderRoutes(api)
		r.registerBridgeRoutes(api)
		r.registerChannelRoutes(api)
		r.registerSubscriptionRoutes(api)
	}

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
			protected.GET("/me", r.me)
		}
	}
}

func (r *Router) registerMetaTraderRoutes(api *gin.RouterGroup) {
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
		strategies.POST("/:id/symbols", r.strategyHandler.AddSymbol)
		strategies.DELETE("/:id/symbols/:symbol_id", r.strategyHandler.DeleteSymbol)
		strategies.DELETE("/:id", r.strategyHandler.Delete)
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

func (r *Router) me(c *gin.Context) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	response.Success(c, http.StatusOK, "User identity retrieved successfully", gin.H{
		"user_id": identity.UserID,
		"role":    identity.Role,
	})
}
