package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AccountUseCase interface {
	Create(ctx context.Context, userID uuid.UUID, input service.CreateAccountInput) (*model.Account, error)
	List(ctx context.Context, userID uuid.UUID) ([]*model.Account, error)
	Get(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*model.Account, error)
	Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, input service.UpdateAccountInput) (*model.Account, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
}

type AccountHandler struct {
	accountService AccountUseCase
}

func NewAccountHandler(accountService AccountUseCase) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

type CreateAccountRequest struct {
	Name        string `json:"name" binding:"required"`
	Login       string `json:"login" binding:"required"`
	Password    string `json:"password" binding:"required"`
	Server      string `json:"server" binding:"required"`
	Broker      string `json:"broker" binding:"required"`
	AccountType string `json:"account_type" binding:"required,oneof=demo live"`
	ExpiresAt   string `json:"expires_at" binding:"required"`
}

type UpdateAccountRequest struct {
	Name      string `json:"name" binding:"required"`
	Password  string `json:"password"`
	Broker    string `json:"broker" binding:"required"`
	ExpiresAt string `json:"expires_at" binding:"required"`
}

// Create godoc
// @Summary Create a MetaTrader account
// @Description Store MetaTrader account credentials owned by the authenticated user.
// @Tags MetaTrader Accounts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateAccountRequest true "MetaTrader account payload"
// @Success 201 {object} response.Envelope{data=model.Account}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts [post]
func (h *AccountHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req CreateAccountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		response.BadRequest(c, "expires_at must be a valid RFC3339 timestamp")
		return
	}

	account, err := h.accountService.Create(
		c.Request.Context(),
		userID,
		service.CreateAccountInput{
			Name:        req.Name,
			Login:       req.Login,
			Password:    req.Password,
			Server:      req.Server,
			Broker:      req.Broker,
			AccountType: model.AccountType(req.AccountType),
			ExpiresAt:   expiresAt,
		},
	)
	if err != nil {
		h.handleAccountError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader account created",
		"account_id", account.ID,
	)

	response.Success(c, http.StatusCreated, "MetaTrader account created successfully", account)
}

// List godoc
// @Summary List MetaTrader accounts
// @Description List all MetaTrader accounts owned by the authenticated user.
// @Tags MetaTrader Accounts
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=[]model.Account}
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts [get]
func (h *AccountHandler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	accounts, err := h.accountService.List(c.Request.Context(), userID)
	if err != nil {
		h.handleAccountError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader accounts retrieved successfully", accounts)
}

// Get godoc
// @Summary Get a MetaTrader account
// @Description Get one MetaTrader account owned by the authenticated user.
// @Tags MetaTrader Accounts
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=model.Account}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id} [get]
func (h *AccountHandler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	account, err := h.accountService.Get(
		c.Request.Context(),
		userID,
		accountID,
	)
	if err != nil {
		h.handleAccountError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader account retrieved successfully", account)
}

// Update godoc
// @Summary Update a MetaTrader account
// @Description Update editable fields of a MetaTrader account owned by the authenticated user.
// @Tags MetaTrader Accounts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param request body UpdateAccountRequest true "MetaTrader account update payload"
// @Success 200 {object} response.Envelope{data=model.Account}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id} [put]
func (h *AccountHandler) Update(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	var req UpdateAccountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		response.BadRequest(c, "expires_at must be a valid RFC3339 timestamp")
		return
	}

	account, err := h.accountService.Update(
		c.Request.Context(),
		userID,
		accountID,
		service.UpdateAccountInput{
			Name:      req.Name,
			Password:  req.Password,
			Broker:    req.Broker,
			ExpiresAt: expiresAt,
		},
	)
	if err != nil {
		h.handleAccountError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader account updated",
		"account_id", account.ID,
	)

	response.Success(c, http.StatusOK, "MetaTrader account updated successfully", account)
}

// Delete godoc
// @Summary Delete a MetaTrader account
// @Description Delete a MetaTrader account owned by the authenticated user.
// @Tags MetaTrader Accounts
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id} [delete]
func (h *AccountHandler) Delete(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	if err := h.accountService.Delete(
		c.Request.Context(),
		userID,
		accountID,
	); err != nil {
		h.handleAccountError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader account deleted",
		"account_id", accountID,
	)

	response.Success(c, http.StatusOK, "MetaTrader account deleted successfully", nil)
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return uuid.Nil, false
	}

	return identity.UserID, true
}

func parseAccountID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid account id")
		return uuid.Nil, false
	}

	return id, true
}

func (h *AccountHandler) handleAccountError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNameRequired),
		errors.Is(err, service.ErrNameTooLong),
		errors.Is(err, service.ErrLoginRequired),
		errors.Is(err, service.ErrLoginTooLong),
		errors.Is(err, service.ErrPasswordRequired),
		errors.Is(err, service.ErrServerRequired),
		errors.Is(err, service.ErrServerTooLong),
		errors.Is(err, service.ErrBrokerRequired),
		errors.Is(err, service.ErrBrokerTooLong),
		errors.Is(err, service.ErrAccountTypeInvalid),
		errors.Is(err, service.ErrExpiryRequired),
		errors.Is(err, service.ErrExpiryInPast):

		response.BadRequest(c, err.Error())

	case errors.Is(err, service.ErrAccountAlreadyExists):
		logging.FromContext(c.Request.Context()).Warn(
			"metatrader account conflict",
			"reason", err.Error(),
		)

		response.Conflict(c, err.Error())

	case errors.Is(err, service.ErrAccountNotFound):
		response.NotFound(c, err.Error())

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process metatrader account",
			"error", err,
		)

		response.InternalServerError(c, "failed to process metatrader account")
	}
}
