package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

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
	Host                 string  `json:"host" binding:"required"`
	Path                 *string `json:"path"`
	Port                 int     `json:"port" binding:"required"`
	TerminalPath         *string `json:"terminal_path"`
	NotifyTelegramToken  *string `json:"notify_telegram_token"`
	NotifyTelegramChatID *string `json:"notify_telegram_chat_id"`
	NotifyWebhookURL     *string `json:"notify_webhook_url"`
	NotifyWebhookSecret  *string `json:"notify_webhook_secret"`
}

type BridgeSecretsResponse struct {
	APIKey string `json:"api_key"`
}

func (req BridgeRequest) toInput() service.BridgeInput {
	return service.BridgeInput{
		Host:                 req.Host,
		Path:                 req.Path,
		Port:                 req.Port,
		TerminalPath:         req.TerminalPath,
		NotifyTelegramToken:  req.NotifyTelegramToken,
		NotifyTelegramChatID: req.NotifyTelegramChatID,
		NotifyWebhookURL:     req.NotifyWebhookURL,
		NotifyWebhookSecret:  req.NotifyWebhookSecret,
	}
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

func (h *BridgeHandler) handleBridgeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrHostRequired),
		errors.Is(err, service.ErrHostTooLong),
		errors.Is(err, service.ErrHostInvalid),
		errors.Is(err, service.ErrPortInvalid),
		errors.Is(err, service.ErrPathTooLong):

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
