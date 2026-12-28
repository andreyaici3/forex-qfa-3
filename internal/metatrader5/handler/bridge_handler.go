package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/masking"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BridgeUseCase interface {
	Create(ctx context.Context, accountID uuid.UUID, input service.BridgeInput) (*model.Bridge, *service.BridgeSecrets, error)
	Get(ctx context.Context, accountID uuid.UUID) (*model.Bridge, error)
	Update(ctx context.Context, accountID uuid.UUID, input service.BridgeInput) (*model.Bridge, error)
	Delete(ctx context.Context, accountID uuid.UUID) error
	RotateAPIKey(ctx context.Context, accountID uuid.UUID) (*service.BridgeSecrets, error)
	RenderEnv(ctx context.Context, accountID uuid.UUID) (string, error)
	CheckStatus(ctx context.Context, accountID uuid.UUID) (*model.BridgeHealth, error)
	CheckBalance(ctx context.Context, accountID uuid.UUID) (*model.BridgeAccountInfo, error)
	ListAll(ctx context.Context) ([]*model.Bridge, error)
	MemberCheckHealth(ctx context.Context, userID uuid.UUID, accountID uuid.UUID) (*model.Bridge, *model.BridgeHealth, error)
	MemberCheckAccount(ctx context.Context, userID uuid.UUID, accountID uuid.UUID) (*model.Bridge, *model.BridgeAccountInfo, error)
}

type BridgeHandler struct {
	bridgeService BridgeUseCase
}

func NewBridgeHandler(bridgeService BridgeUseCase) *BridgeHandler {
	return &BridgeHandler{
		bridgeService: bridgeService,
	}
}

type BridgeRequest struct {
	Scheme                 string  `json:"scheme"`
	Host                   string  `json:"host" binding:"required"`
	Path                   *string `json:"path"`
	Port                   int     `json:"port" binding:"required"`
	TerminalPath           *string `json:"terminal_path"`
	MT5Port                *int    `json:"mt5_port"`
	DefaultMagic           *int64  `json:"default_magic"`
	DefaultDeviationPoints *int    `json:"default_deviation_points"`
	DefaultComment         *string `json:"default_comment"`
	NotifyEnabled          *bool   `json:"notify_enabled"`
	NotifyTelegramToken    *string `json:"notify_telegram_token"`
	NotifyTelegramChatID   *string `json:"notify_telegram_chat_id"`
	NotifyWebhookURL       *string `json:"notify_webhook_url"`
	NotifyWebhookSecret    *string `json:"notify_webhook_secret"`
}

type BridgeSecretsResponse struct {
	APIKey string `json:"api_key"`
}

func (req BridgeRequest) toInput() service.BridgeInput {
	return service.BridgeInput{
		Scheme:                 req.Scheme,
		Host:                   req.Host,
		Path:                   req.Path,
		Port:                   req.Port,
		TerminalPath:           req.TerminalPath,
		MT5Port:                req.MT5Port,
		DefaultMagic:           req.DefaultMagic,
		DefaultDeviationPoints: req.DefaultDeviationPoints,
		DefaultComment:         req.DefaultComment,
		NotifyEnabled:          req.NotifyEnabled,
		NotifyTelegramToken:    req.NotifyTelegramToken,
		NotifyTelegramChatID:   req.NotifyTelegramChatID,
		NotifyWebhookURL:       req.NotifyWebhookURL,
		NotifyWebhookSecret:    req.NotifyWebhookSecret,
	}
}

// ListAll godoc
// @Summary List all MetaTrader bridges (admin)
// @Description List all bridges across accounts. Secrets are never included.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=map[string][]model.Bridge}
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/bridges [get]
func (h *BridgeHandler) ListAll(c *gin.Context) {
	bridges, err := h.bridgeService.ListAll(c.Request.Context())
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader bridges retrieved successfully", gin.H{
		"bridges": bridges,
	})
}

// Create godoc
// @Summary Create a bridge for a MetaTrader account
// @Description Attach a bridge to an account. Admin only. Host/port must be unique. The API key is generated and returned once.
// @Tags MetaTrader Bridges
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param request body BridgeRequest true "Bridge payload"
// @Success 201 {object} response.Envelope{data=BridgeSecretsResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge [post]
func (h *BridgeHandler) Create(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	var req BridgeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	bridge, secrets, err := h.bridgeService.Create(
		c.Request.Context(),
		accountID,
		req.toInput(),
	)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader bridge created",
		"account_id", accountID,
		"bridge_id", bridge.ID,
		"host", bridge.Host,
		"port", bridge.Port,
	)

	response.Success(
		c,
		http.StatusCreated,
		"MetaTrader bridge created successfully",
		gin.H{
			"bridge":  bridge,
			"api_key": secrets.APIKey,
		},
	)
}

// Get godoc
// @Summary Get the bridge of a MetaTrader account
// @Description Get the bridge attached to an account. Admin only.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=model.Bridge}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge [get]
func (h *BridgeHandler) Get(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	bridge, err := h.bridgeService.Get(c.Request.Context(), accountID)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader bridge retrieved successfully", bridge)
}

// Update godoc
// @Summary Update the bridge of a MetaTrader account
// @Description Update host, port, path, terminal path and notification settings. Admin only. Host/port must be unique.
// @Tags MetaTrader Bridges
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param request body BridgeRequest true "Bridge payload"
// @Success 200 {object} response.Envelope{data=model.Bridge}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge [put]
func (h *BridgeHandler) Update(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	var req BridgeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	bridge, err := h.bridgeService.Update(
		c.Request.Context(),
		accountID,
		req.toInput(),
	)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader bridge updated",
		"account_id", accountID,
		"bridge_id", bridge.ID,
	)

	response.Success(c, http.StatusOK, "MetaTrader bridge updated successfully", bridge)
}

// Delete godoc
// @Summary Delete the bridge of a MetaTrader account
// @Description Delete the bridge attached to an account. Admin only.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge [delete]
func (h *BridgeHandler) Delete(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	if err := h.bridgeService.Delete(c.Request.Context(), accountID); err != nil {
		h.handleBridgeError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader bridge deleted",
		"account_id", accountID,
	)

	response.Success(c, http.StatusOK, "MetaTrader bridge deleted successfully", nil)
}

// RotateAPIKey godoc
// @Summary Rotate the bridge API key
// @Description Generate a new API key for the bridge. Admin only. The new key is returned once; the old key stops working.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=BridgeSecretsResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge/rotate-key [post]
func (h *BridgeHandler) RotateAPIKey(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	secrets, err := h.bridgeService.RotateAPIKey(c.Request.Context(), accountID)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader bridge api key rotated",
		"account_id", accountID,
	)

	response.Success(
		c,
		http.StatusOK,
		"MetaTrader bridge API key rotated successfully",
		BridgeSecretsResponse{APIKey: secrets.APIKey},
	)
}

// DownloadEnv godoc
// @Summary Download the bridge environment file
// @Description Render and download the .env file for the bridge. Admin only. Secrets are decrypted server-side.
// @Tags MetaTrader Bridges
// @Produce plain/text
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {string} string ".env file"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge/env [get]
func (h *BridgeHandler) DownloadEnv(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	content, err := h.bridgeService.RenderEnv(c.Request.Context(), accountID)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader bridge env downloaded",
		"account_id", accountID,
	)

	filename := fmt.Sprintf("bridge-%s.env", accountID)

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(content))
}

// CheckStatus godoc
// @Summary Check the bridge status
// @Description Call the bridge GET /health through the stored host/port using the decrypted API key. Admin only.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=model.BridgeHealth}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 504 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge/status [get]
func (h *BridgeHandler) CheckStatus(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	health, err := h.bridgeService.CheckStatus(c.Request.Context(), accountID)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader bridge status retrieved successfully", health)
}

// CheckBalance godoc
// @Summary Check the bridge account balance
// @Description Call the bridge GET /account/info through the stored host/port using the decrypted API key. Returns balance, equity, margin and account details. Admin only.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=model.BridgeAccountInfo}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Failure 504 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/bridge/balance [get]
func (h *BridgeHandler) CheckBalance(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	info, err := h.bridgeService.CheckBalance(c.Request.Context(), accountID)
	if err != nil {
		h.handleBridgeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader account info retrieved successfully", info)
}

// MemberHealth godoc
// @Summary Check the bridge health for the member's account
// @Description Verify the authenticated member owns the account, call the bridge GET /health, and return masked endpoint details.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/me/mt5-accounts/{id}/bridge-health [get]
func (h *BridgeHandler) MemberHealth(c *gin.Context) {
	userID, accountID, ok := memberBridgeTarget(c)
	if !ok {
		return
	}
	start := time.Now()
	bridge, health, err := h.bridgeService.MemberCheckHealth(c.Request.Context(), userID, accountID)
	if err != nil && bridge == nil {
		h.handleMemberBridgeError(c, err)
		return
	}
	latency := time.Since(start).Milliseconds()
	data := gin.H{
		"healthy":    err == nil,
		"latency_ms": latency,
		"checked_at": time.Now().UTC().Format(time.RFC3339),
		"host":       masking.Host(bridge.Host),
		"port":       masking.Port(bridge.Port),
	}
	if err != nil {
		data["message"] = masking.Text(err.Error())
	} else if health != nil {
		data["status"] = health.Status
		data["mt5_connected"] = health.MT5Connected
		data["account_available"] = health.AccountAvailable
		data["account"] = health.Account
	}
	response.Success(c, http.StatusOK, "Bridge health checked successfully", data)
}

// MemberAccount godoc
// @Summary Check the MT5 account info through the bridge
// @Description Verify ownership, call bridge GET /account/info, and return masked endpoint details.
// @Tags MetaTrader Bridges
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 502 {object} response.Envelope
// @Router /api/v1/me/mt5-accounts/{id}/bridge-account [get]
func (h *BridgeHandler) MemberAccount(c *gin.Context) {
	userID, accountID, ok := memberBridgeTarget(c)
	if !ok {
		return
	}
	bridge, info, err := h.bridgeService.MemberCheckAccount(c.Request.Context(), userID, accountID)
	if err != nil {
		if bridge == nil {
			h.handleMemberBridgeError(c, err)
			return
		}
		response.Error(c, http.StatusBadGateway, "gagal check akun MT5: "+masking.Text(err.Error()))
		return
	}
	response.Success(c, http.StatusOK, "Bridge account checked successfully", gin.H{
		"account":    info,
		"checked_at": time.Now().UTC().Format(time.RFC3339),
		"host":       masking.Host(bridge.Host),
		"port":       masking.Port(bridge.Port),
	})
}

func memberBridgeTarget(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return uuid.Nil, uuid.Nil, false
	}
	accountID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid account id")
		return uuid.Nil, uuid.Nil, false
	}
	return identity.UserID, accountID, true
}

func (h *BridgeHandler) handleMemberBridgeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrAccountNotFound):
		response.NotFound(c, "akun MT5 tidak ditemukan")
	case errors.Is(err, service.ErrBridgeNotFound):
		response.BadRequest(c, "bridge belum diatur admin untuk akun ini")
	case errors.Is(err, service.ErrEncryption):
		response.InternalServerError(c, "gagal mendekripsi API key bridge")
	default:
		logging.FromContext(c.Request.Context()).Error("failed to check member bridge", "error", err)
		response.InternalServerError(c, "gagal memeriksa bridge")
	}
}

func (h *BridgeHandler) handleBridgeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrHostRequired),
		errors.Is(err, service.ErrHostTooLong),
		errors.Is(err, service.ErrHostInvalid),
		errors.Is(err, service.ErrPortInvalid),
		errors.Is(err, service.ErrPathTooLong),
		errors.Is(err, service.ErrSchemeInvalid),
		errors.Is(err, service.ErrMT5PortInvalid),
		errors.Is(err, service.ErrMagicInvalid),
		errors.Is(err, service.ErrDeviationInvalid),
		errors.Is(err, service.ErrCommentTooLong):

		response.BadRequest(c, err.Error())

	case errors.Is(err, service.ErrHostPortTaken),
		errors.Is(err, service.ErrBridgeAlreadyExists):

		logging.FromContext(c.Request.Context()).Warn(
			"metatrader bridge conflict",
			"reason", err.Error(),
		)

		response.Conflict(c, err.Error())

	case errors.Is(err, service.ErrAccountNotFound):
		response.NotFound(c, err.Error())

	case errors.Is(err, service.ErrBridgeNotFound):
		response.NotFound(c, err.Error())

	case errors.Is(err, service.ErrBridgeUnreachable):
		logging.FromContext(c.Request.Context()).Warn(
			"metatrader bridge unreachable",
			"reason", err.Error(),
		)

		response.Error(c, http.StatusBadGateway, "bridge is unreachable")

	case errors.Is(err, service.ErrBridgeAuthFailed):
		logging.FromContext(c.Request.Context()).Warn(
			"metatrader bridge rejected api key",
			"reason", err.Error(),
		)

		response.Error(c, http.StatusBadGateway, "bridge rejected the api key")

	case errors.Is(err, service.ErrBridgeBadResponse):
		logging.FromContext(c.Request.Context()).Warn(
			"metatrader bridge bad response",
			"reason", err.Error(),
		)

		response.Error(c, http.StatusBadGateway, "bridge returned an invalid response")

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process metatrader bridge",
			"error", err,
		)

		response.InternalServerError(c, "failed to process metatrader bridge")
	}
}
