package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/andreyaici3/forex-qfa-3/internal/masking"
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
	ListAdmin(ctx context.Context) ([]*model.Account, error)
	ExtendLicense(ctx context.Context, id uuid.UUID, months int) (*model.Account, error)
	ExtendLicenseDays(ctx context.Context, id uuid.UUID, days int) (*model.Account, error)
	SetLicenseExpiry(ctx context.Context, id uuid.UUID, expires time.Time) (*model.Account, error)
	RevokeLicense(ctx context.Context, id uuid.UUID) (*model.Account, error)
}

type memberBridgeLookup interface {
	FindByAccountID(ctx context.Context, accountID uuid.UUID) (*model.Bridge, error)
}

type AccountHandler struct {
	accountService AccountUseCase
	bridgeLookup   memberBridgeLookup
}

func NewAccountHandler(accountService AccountUseCase, bridgeLookup ...memberBridgeLookup) *AccountHandler {
	handler := &AccountHandler{
		accountService: accountService,
	}
	if len(bridgeLookup) > 0 {
		handler.bridgeLookup = bridgeLookup[0]
	}
	return handler
}

// memberAccountView masks bridge endpoint details before returning an account
// to a member. Admin endpoints return raw data separately.
func (h *AccountHandler) memberAccountView(ctx context.Context, account *model.Account) map[string]any {
	if account == nil {
		return nil
	}
	raw, _ := json.Marshal(account)
	var view map[string]any
	_ = json.Unmarshal(raw, &view)
	if view == nil {
		view = map[string]any{}
	}
	if h.bridgeLookup == nil {
		return view
	}
	bridge, err := h.bridgeLookup.FindByAccountID(ctx, account.ID)
	if err != nil || bridge == nil {
		return view
	}
	scheme := bridge.Scheme
	if scheme == "" {
		scheme = "http"
	}
	view["bridge_scheme"] = scheme
	view["bridge_host"] = masking.Host(bridge.Host)
	view["bridge_port"] = masking.Port(bridge.Port)
	if bridge.Path != nil && *bridge.Path != "" {
		view["bridge_path"] = masking.Path(*bridge.Path)
	}
	if bridge.MT5Port > 0 {
		view["mt5_port"] = masking.Port(bridge.MT5Port)
	}
	if bridge.TerminalPath != nil && *bridge.TerminalPath != "" {
		view["mt5_terminal_path"] = masking.Path(*bridge.TerminalPath)
	}
	if bridge.NotifyWebhookURL != nil && *bridge.NotifyWebhookURL != "" {
		view["mt5_notify_webhook_url"] = masking.Endpoint(*bridge.NotifyWebhookURL)
	}
	view["bridge_configured"] = bridge.Host != "" && bridge.Port > 0 && bridge.APIKeyEncrypted != ""
	view["has_bridge_api_key"] = bridge.APIKeyEncrypted != ""
	view["has_mt5_notify_telegram_token"] = bridge.NotifyTelegramTokenEncrypted != nil && *bridge.NotifyTelegramTokenEncrypted != ""
	view["has_mt5_notify_webhook_secret"] = bridge.NotifyWebhookSecretEncrypted != nil && *bridge.NotifyWebhookSecretEncrypted != ""
	return view
}

type CreateAccountRequest struct {
	Name        string `json:"name" binding:"required"`
	Login       string `json:"login" binding:"required"`
	Password    string `json:"password" binding:"required"`
	Server      string `json:"server" binding:"required"`
	Broker      string `json:"broker" binding:"required"`
	AccountType string `json:"account_type" binding:"required,oneof=demo live"`
	Currency    string `json:"currency" enums:"USD,IDR,USC"`
}

type UpdateAccountRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password"`
	Broker   string `json:"broker" binding:"required"`
	Currency string `json:"currency" enums:"USD,IDR,USC"`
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
			Currency:    model.Currency(req.Currency),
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

	response.Success(c, http.StatusCreated, "MetaTrader account created successfully", h.memberAccountView(c.Request.Context(), account))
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

	views := make([]map[string]any, 0, len(accounts))
	for _, account := range accounts {
		views = append(views, h.memberAccountView(c.Request.Context(), account))
	}
	response.Success(c, http.StatusOK, "MetaTrader accounts retrieved successfully", views)
}

// LicenseSummary godoc
// @Summary License summary for the authenticated member
// @Description Returns license status counts and per-account license details for billing page.
// @Tags MetaTrader Accounts
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/me/license-summary [get]
func (h *AccountHandler) LicenseSummary(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	accounts, err := h.accountService.List(c.Request.Context(), userID)
	if err != nil {
		h.handleAccountError(c, err)
		return
	}
	now := time.Now()
	items := make([]gin.H, 0, len(accounts))
	activeCount, expiredCount, inactiveCount := 0, 0, 0
	for _, account := range accounts {
		status := "inactive"
		if account.ExpiresAt != nil {
			if account.ExpiresAt.After(now) {
				status = "active"
				activeCount++
			} else {
				status = "expired"
				expiredCount++
			}
		} else {
			inactiveCount++
		}
		items = append(items, gin.H{
			"id":                 account.ID,
			"name":               account.Name,
			"label":              account.Name,
			"login":              account.Login,
			"currency":           account.Currency,
			"status":             status,
			"is_active":          status == "active",
			"license_expires_at": account.ExpiresAt,
			"expires_at":         account.ExpiresAt,
		})
	}
	response.Success(c, http.StatusOK, "license summary retrieved successfully", gin.H{
		"is_subscriber_active": activeCount > 0,
		"total_accounts":       len(accounts),
		"active_accounts":      activeCount,
		"expired_accounts":     expiredCount,
		"inactive_accounts":    inactiveCount,
		"accounts":             items,
	})
}

// ListAdmin godoc
// @Summary List all MetaTrader accounts (admin)
// @Description List all MetaTrader accounts across members for admin management. Passwords and bridge secrets are never included.
// @Tags MetaTrader Accounts
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=map[string][]model.Account}
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/mt5-accounts [get]
func (h *AccountHandler) ListAdmin(c *gin.Context) {
	accounts, err := h.accountService.ListAdmin(c.Request.Context())
	if err != nil {
		h.handleAccountError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader accounts retrieved successfully", gin.H{
		"accounts": accounts,
	})
}

type GrantLicenseRequest struct {
	Months    *int    `json:"months"`
	Days      *int    `json:"days"`
	ExpiresAt *string `json:"expires_at"`
}

// GrantLicense godoc
// @Summary Grant or extend a MetaTrader account license
// @Description Set/extend account expires_at. Send exactly one of months, days, or expires_at (RFC3339). Admin only.
// @Tags MetaTrader Accounts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param request body GrantLicenseRequest true "License payload"
// @Success 200 {object} response.Envelope{data=model.Account}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/mt5-accounts/{id}/license [post]
func (h *AccountHandler) GrantLicense(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}
	var req GrantLicenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	provided := 0
	for _, set := range []bool{req.Months != nil, req.Days != nil, req.ExpiresAt != nil} {
		if set {
			provided++
		}
	}
	if provided != 1 {
		response.BadRequest(c, "send exactly one of months, days, or expires_at")
		return
	}
	var (
		account *model.Account
		err     error
	)
	switch {
	case req.Months != nil:
		account, err = h.accountService.ExtendLicense(c.Request.Context(), accountID, *req.Months)
	case req.Days != nil:
		account, err = h.accountService.ExtendLicenseDays(c.Request.Context(), accountID, *req.Days)
	default:
		expires, parseErr := time.Parse(time.RFC3339, *req.ExpiresAt)
		if parseErr != nil {
			response.BadRequest(c, "expires_at must be in RFC3339 format")
			return
		}
		account, err = h.accountService.SetLicenseExpiry(c.Request.Context(), accountID, expires)
	}
	if err != nil {
		h.handleAccountError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "MetaTrader account license updated successfully", account)
}

// RevokeLicense godoc
// @Summary Revoke a MetaTrader account license
// @Description Clear account expires_at so the account becomes inactive. Admin only.
// @Tags MetaTrader Accounts
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=model.Account}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/mt5-accounts/{id}/license [delete]
func (h *AccountHandler) RevokeLicense(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}
	account, err := h.accountService.RevokeLicense(c.Request.Context(), accountID)
	if err != nil {
		h.handleAccountError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "MetaTrader account license revoked successfully", account)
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

	response.Success(c, http.StatusOK, "MetaTrader account retrieved successfully", h.memberAccountView(c.Request.Context(), account))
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

	account, err := h.accountService.Update(
		c.Request.Context(),
		userID,
		accountID,
		service.UpdateAccountInput{
			Name:     req.Name,
			Password: req.Password,
			Broker:   req.Broker,
			Currency: model.Currency(req.Currency),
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

	response.Success(c, http.StatusOK, "MetaTrader account updated successfully", h.memberAccountView(c.Request.Context(), account))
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
		errors.Is(err, service.ErrCurrencyInvalid),
		errors.Is(err, service.ErrLicenseInvalid):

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
