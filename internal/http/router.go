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
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	authHandler    *authHandler.AuthHandler
	authMiddleware *authMiddleware.AuthMiddleware
	accountHandler *mt5Handler.AccountHandler
	channelHandler *channelHandler.ChannelHandler
	logger         *slog.Logger
}

func NewRouter(
	authHandler *authHandler.AuthHandler,
	authMiddleware *authMiddleware.AuthMiddleware,
	accountHandler *mt5Handler.AccountHandler,
	channelHandler *channelHandler.ChannelHandler,
	logger *slog.Logger,
) *Router {
	if logger == nil {
		logger = slog.Default()
	}

	return &Router{
		authHandler:    authHandler,
		authMiddleware: authMiddleware,
		accountHandler: accountHandler,
		channelHandler: channelHandler,
		logger:         logger,
	}
}

func (r *Router) Setup() *gin.Engine {
	// Gin's debug banner and per-route dumps bypass the structured logger, so
	// keep gin quiet and let the application logger own all output.
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	router := gin.New()

	// Global middleware. RequestID runs first so every later log line and the
	// access log carry the same request_id.
	router.Use(
		httpMiddleware.RequestID(r.logger),
		httpMiddleware.RequestLogger(r.logger),
		httpMiddleware.Recovery(),
	)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "Application is healthy", nil)
	})

	// API version 1
	api := router.Group("/api/v1")
	{
		r.registerAuthRoutes(api)
		r.registerMetaTraderRoutes(api)
		r.registerChannelRoutes(api)
	}

	return router
}

func (r *Router) registerAuthRoutes(api *gin.RouterGroup) {
	auth := api.Group("/auth")
	{
		// Public routes
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)

		// Protected routes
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
