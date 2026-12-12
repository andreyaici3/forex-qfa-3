package http

import (
	"net/http"

	authHandler "github.com/andreyaici3/forex-qfa-3/internal/auth/handler"
	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	authHandler    *authHandler.AuthHandler
	authMiddleware *authMiddleware.AuthMiddleware
}

func NewRouter(
	authHandler *authHandler.AuthHandler,
	authMiddleware *authMiddleware.AuthMiddleware,
) *Router {
	return &Router{
		authHandler:    authHandler,
		authMiddleware: authMiddleware,
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "Application is healthy", nil)
	})

	// API version 1
	api := router.Group("/api/v1")
	{
		r.registerAuthRoutes(api)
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
