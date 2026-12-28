package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/andreyaici3/forex-qfa-3/internal/signal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SignalUseCase interface {
	Ingest(ctx context.Context, input service.IngestInput) (*service.IngestResult, error)
	List(ctx context.Context, status string, symbol string, chatID string, limit int) ([]*model.Signal, error)
	Get(ctx context.Context, id uuid.UUID) (*model.Signal, []*model.SignalTPHit, error)
}

type SignalHandler struct {
	signalService SignalUseCase
	allowedChatID string
}

func NewSignalHandler(signalService SignalUseCase, allowedChatID ...string) *SignalHandler {
	allowed := ""
	if len(allowedChatID) > 0 {
		allowed = strings.TrimSpace(allowedChatID[0])
	}

	return &SignalHandler{
		signalService: signalService,
		allowedChatID: allowed,
	}
}

type IngestRequest struct {
	Symbol     string `json:"symbol"`
	ChatID     string `json:"chat_id"`
	Zone       string `json:"zone"`
	Direction  string `json:"direction"`
	TakeProfit string `json:"take_profit"`
	HitTP      string `json:"hit_tp"`
	TPIndex    string `json:"tp_index"`
}

type SignalListResponse struct {
	Signals []*model.Signal `json:"signals"`
}

type SignalDetailResponse struct {
	Signal *model.Signal        `json:"signal"`
	Hits   []*model.SignalTPHit `json:"hits"`
}

// Ingest godoc
// @Summary Ingest signal entry or TP hit
// @Description Receive signal payload. Entry payload has symbol, zone, direction, take_profit, chat_id. TP hit payload has symbol, direction, chat_id, hit_tp and optional tp_index (duplicate hits are ignored). Opposite direction for the same symbol and chat_id closes the previous active signal. Protected by X-API-KEY header. If SIGNAL_ALLOWED_CHAT_ID is configured, payloads from other chat_id values are acknowledged with 200 OK but not processed.
// @Tags Signals
// @Accept json
// @Produce json
// @Param X-API-KEY header string true "API Key"
// @Param request body IngestRequest true "Signal payload"
// @Success 201 {object} response.Envelope{data=service.IngestResult}
// @Success 200 {object} response.Envelope{data=service.IngestResult}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/signals/ingest [post]
func (h *SignalHandler) Ingest(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	var req IngestRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	if h.allowedChatID != "" && strings.TrimSpace(req.ChatID) != h.allowedChatID {
		response.Success(c, http.StatusOK, "Signal ignored: chat_id not allowed", nil)
		return
	}

	result, err := h.signalService.Ingest(c.Request.Context(), service.IngestInput{
		Symbol:     req.Symbol,
		ChatID:     req.ChatID,
		Direction:  req.Direction,
		Zone:       req.Zone,
		TakeProfit: req.TakeProfit,
		HitTP:      req.HitTP,
		TPIndex:    req.TPIndex,
		RawPayload: raw,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	status := http.StatusOK
	if result.Action == "entry_created" || result.Action == "opposite_closed_and_entry_created" {
		status = http.StatusCreated
	}

	response.Success(c, status, "Signal processed successfully", result)
}

// List godoc
// @Summary List recorded signals
// @Description List signal history with optional filters. Admin only.
// @Tags Signals
// @Produce json
// @Security BearerAuth
// @Param status query string false "active or closed"
// @Param symbol query string false "Symbol"
// @Param chat_id query string false "Chat ID"
// @Param limit query int false "Limit (default 100, max 500)"
// @Success 200 {object} response.Envelope{data=SignalListResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/signals [get]
func (h *SignalHandler) List(c *gin.Context) {
	limit := 0
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 500 {
			response.BadRequest(c, "limit must be between 1 and 500")
			return
		}
		limit = parsed
	}

	signals, err := h.signalService.List(
		c.Request.Context(),
		c.Query("status"),
		c.Query("symbol"),
		c.Query("chat_id"),
		limit,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Signals retrieved successfully", SignalListResponse{Signals: signals})
}

// Get godoc
// @Summary Get recorded signal detail
// @Description Get one recorded signal with its TP hit history. Admin only.
// @Tags Signals
// @Produce json
// @Security BearerAuth
// @Param id path string true "Signal ID"
// @Success 200 {object} response.Envelope{data=SignalDetailResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/admin/signals/{id} [get]
func (h *SignalHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid signal id")
		return
	}

	signal, hits, err := h.signalService.Get(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Signal retrieved successfully", SignalDetailResponse{
		Signal: signal,
		Hits:   hits,
	})
}

// ListMine godoc
// @Summary List recorded signals for member
// @Description List recorded signals visible to the authenticated member. Subscription gating will be added later.
// @Tags Signals
// @Produce json
// @Security BearerAuth
// @Param status query string false "active or closed"
// @Param symbol query string false "Symbol"
// @Param chat_id query string false "Chat ID"
// @Param limit query int false "Limit (default 100, max 500)"
// @Success 200 {object} response.Envelope{data=SignalListResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/me/signals [get]
func (h *SignalHandler) ListMine(c *gin.Context) {
	h.List(c)
}

// GetMine godoc
// @Summary Get recorded signal detail for member
// @Description Get one recorded signal with TP hit history for the authenticated member. Subscription gating will be added later.
// @Tags Signals
// @Produce json
// @Security BearerAuth
// @Param id path string true "Signal ID"
// @Success 200 {object} response.Envelope{data=SignalDetailResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/me/signals/{id} [get]
func (h *SignalHandler) GetMine(c *gin.Context) {
	h.Get(c)
}

func (h *SignalHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		response.BadRequest(c, err.Error())
	case errors.Is(err, service.ErrActiveSignalNotFound),
		errors.Is(err, service.ErrSignalNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrSignalDirectionMismatch):
		response.Conflict(c, err.Error())
	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process signal",
			"error", err,
		)
		response.InternalServerError(c, "failed to process signal")
	}
}
