package trading

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	mt5Service "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{service: service, logger: logger}
}

func parseHistoryPaging(c *gin.Context) (int, int) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// MemberListPositions godoc
// @Summary List execution and P&L history for a member MT5 account
// @Description Returns signal execution history joined with signal TP progress, realized P&L, account balance/equity from bridge, and estimated growth summary.
// @Tags Trading History
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param limit query int false "Limit" default(100)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.Envelope{data=HistoryResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/me/mt5-accounts/{id}/positions [get]
func (h *Handler) MemberListPositions(c *gin.Context) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}
	limit, offset := parseHistoryPaging(c)
	data, err := h.service.MemberHistory(c.Request.Context(), identity.UserID, accountID, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Position history retrieved successfully", data)
}

// MemberStreamPositions godoc
// @Summary Stream realtime position history via SSE
// @Description Keeps an SSE connection open and pushes fresh execution history, open positions, pending limit orders, and account equity roughly every second while the page is open.
// @Tags Trading History
// @Produce text/event-stream
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param limit query int false "Limit" default(200)
// @Param offset query int false "Offset" default(0)
// @Success 200 {string} string "SSE stream (event: history, data: HistoryResponse)"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Router /api/v1/me/mt5-accounts/{id}/positions/stream [get]
func (h *Handler) MemberStreamPositions(c *gin.Context) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}
	if h.service.accounts != nil {
		account, err := h.service.accounts.FindByID(c.Request.Context(), identity.UserID, accountID)
		if err != nil || account == nil {
			if err != nil {
				h.handleError(c, err)
				return
			}
			response.NotFound(c, "akun MT5 tidak ditemukan")
			return
		}
	}
	limit, offset := parseHistoryPaging(c)
	if limit > 200 {
		limit = 200
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	c.Writer.Flush()

	ctx := c.Request.Context()
	send := func(evt string, payload any) bool {
		raw, err := json.Marshal(payload)
		if err != nil {
			return true
		}
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", evt, raw); err != nil {
			return false
		}
		c.Writer.Flush()
		return true
	}

	emit := func() bool {
		data, err := h.service.StreamMemberHistory(ctx, accountID, limit, offset)
		if err != nil {
			return send("stream_error", gin.H{"message": "gagal memproses riwayat posisi"})
		}
		return send("history", data)
	}

	if !emit() {
		return
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !emit() {
				return
			}
		}
	}
}

// MemberReconcilePositions godoc
// @Summary Reconcile member account positions with bridge
// @Description Sync active orders/positions and fill missing realized P&L for closed executions from the MT5 bridge.
// @Tags Trading History
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=SyncResult}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/me/mt5-accounts/{id}/positions/reconcile [post]
func (h *Handler) MemberReconcilePositions(c *gin.Context) {
	h.reconcileMemberPositions(c)
}

// MemberReconcileBridgePositions godoc
// @Summary Reconcile member account positions with bridge (alias)
// @Description Alias of /positions/reconcile. Sync active orders/positions and fill missing realized P&L for closed executions from the MT5 bridge.
// @Tags Trading History
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Success 200 {object} response.Envelope{data=SyncResult}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/me/mt5-accounts/{id}/bridge-reconcile [post]
func (h *Handler) MemberReconcileBridgePositions(c *gin.Context) {
	h.reconcileMemberPositions(c)
}

func (h *Handler) reconcileMemberPositions(c *gin.Context) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}
	if h.service.accounts != nil {
		account, err := h.service.accounts.FindByID(c.Request.Context(), identity.UserID, accountID)
		if err != nil || account == nil {
			if err != nil {
				h.handleError(c, err)
				return
			}
			response.NotFound(c, "akun MT5 tidak ditemukan")
			return
		}
	}
	res, err := h.service.ReconcileAccount(c.Request.Context(), accountID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Position history reconciled successfully", res)
}

// AdminListPositions godoc
// @Summary List execution and P&L history for any MT5 account
// @Description Admin view of execution history with signal TP progress and account growth summary.
// @Tags Trading History
// @Produce json
// @Security BearerAuth
// @Param id path string true "Account ID"
// @Param limit query int false "Limit" default(100)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.Envelope{data=HistoryResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/mt5-accounts/{id}/positions [get]
func (h *Handler) AdminListPositions(c *gin.Context) {
	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}
	limit, offset := parseHistoryPaging(c)
	data, err := h.service.AdminHistory(c.Request.Context(), accountID, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Position history retrieved successfully", data)
}

func parseAccountID(c *gin.Context) (uuid.UUID, bool) {
	accountID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid account id")
		return uuid.Nil, false
	}
	return accountID, true
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, mt5Service.ErrAccountNotFound):
		response.NotFound(c, "akun MT5 tidak ditemukan")
	case errors.Is(err, mt5Service.ErrBridgeNotFound):
		response.BadRequest(c, "bridge belum diatur admin untuk akun ini")
	default:
		logging.FromContext(c.Request.Context()).Error("trading history failed", "error", err)
		response.InternalServerError(c, "gagal memproses riwayat posisi")
	}
}
