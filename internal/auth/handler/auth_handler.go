package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/service"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthUseCase interface {
	Register(ctx context.Context, input service.RegisterInput) (*model.User, error)
	Login(ctx context.Context, input service.LoginInput) (*model.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type TokenGenerator interface {
	Generate(user *model.User) (string, error)
}

type AuthHandler struct {
	authService  AuthUseCase
	tokenManager TokenGenerator
	tokenTTL     time.Duration
}

func NewAuthHandler(
	authService AuthUseCase,
	tokenManager TokenGenerator,
	tokenTTL time.Duration,
) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		tokenManager: tokenManager,
		tokenTTL:     tokenTTL,
	}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   int64       `json:"expires_in"`
	User        *model.User `json:"user"`
}

// Register godoc
// @Summary Register a new user
// @Description Register a new member account.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration payload"
// @Success 201 {object} response.Envelope{data=AuthResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	user, err := h.authService.Register(
		c.Request.Context(),
		service.RegisterInput{
			Name:     req.Name,
			Email:    req.Email,
			Password: req.Password,
		},
	)
	if err != nil {
		h.handleRegisterError(c, err)
		return
	}

	h.respondWithToken(
		c,
		http.StatusCreated,
		"Registration successful",
		user,
	)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and generate access token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} response.Envelope{data=AuthResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	user, err := h.authService.Login(
		c.Request.Context(),
		service.LoginInput{
			Email:    req.Email,
			Password: req.Password,
		},
	)
	if err != nil {
		h.handleLoginError(c, err)
		return
	}

	h.respondWithToken(
		c,
		http.StatusOK,
		"Login successful",
		user,
	)
}

// Me godoc
// @Summary Get current user profile
// @Description Return the authenticated user's profile.
// @Tags Authentication
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=model.User}
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	identity, exists := middleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	user, err := h.authService.GetUser(c.Request.Context(), identity.UserID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, "user not found")
			return
		}

		logging.FromContext(c.Request.Context()).Error(
			"failed to get user profile",
			"error", err,
		)

		response.InternalServerError(c, "failed to get user profile")
		return
	}

	response.Success(c, http.StatusOK, "User profile retrieved successfully", user)
}

func (h *AuthHandler) respondWithToken(
	c *gin.Context,
	status int,
	message string,
	user *model.User,
) {
	accessToken, err := h.tokenManager.Generate(user)
	if err != nil {
		response.InternalServerError(c, "failed to generate access token")
		return
	}

	response.Success(c, status, message, AuthResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(h.tokenTTL.Seconds()),
		User:        user,
	})
}

func (h *AuthHandler) handleRegisterError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNameRequired),
		errors.Is(err, service.ErrNameTooLong),
		errors.Is(err, service.ErrEmailRequired),
		errors.Is(err, service.ErrEmailInvalid),
		errors.Is(err, service.ErrPasswordRequired),
		errors.Is(err, service.ErrPasswordTooShort),
		errors.Is(err, service.ErrPasswordTooLong):

		response.BadRequest(c, err.Error())

	case errors.Is(err, service.ErrEmailAlreadyExists):
		logging.FromContext(c.Request.Context()).Warn(
			"registration rejected",
			"reason", err.Error(),
		)

		response.Conflict(c, err.Error())

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to register user",
			"error", err,
		)

		response.InternalServerError(c, "failed to register user")
	}
}

func (h *AuthHandler) handleLoginError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrInvalidCredentials) {
		logging.FromContext(c.Request.Context()).Warn(
			"login rejected",
			"reason", "invalid credentials",
		)

		response.Unauthorized(c, "invalid email or password")
		return
	}

	logging.FromContext(c.Request.Context()).Error(
		"failed to login",
		"error", err,
	)

	response.InternalServerError(c, "failed to login")
}
