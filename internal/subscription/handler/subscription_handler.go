package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/andreyaici3/forex-qfa-3/internal/subscription/model"
	"github.com/andreyaici3/forex-qfa-3/internal/subscription/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SubscriptionUseCase is the behaviour the subscription handlers need.
type SubscriptionUseCase interface {
	CreateCode(ctx context.Context, adminID uuid.UUID, input service.CodeInput) (*model.Code, error)
	ListCodes(ctx context.Context, channelID uuid.UUID) ([]*model.Code, error)
	RevokeCode(ctx context.Context, id uuid.UUID) error
	Redeem(ctx context.Context, code string, userID uuid.UUID) (*model.Subscription, error)
	Assign(ctx context.Context, channelID, userID uuid.UUID, expiresAt *time.Time) (*model.Subscription, error)
	Revoke(ctx context.Context, userID, channelID uuid.UUID) error
	ListSubscriptions(ctx context.Context, userID uuid.UUID) ([]*model.SubscriptionWithChannel, error)
	ListChannelSubscriptions(ctx context.Context, channelID uuid.UUID) ([]*model.SubscriptionWithChannel, error)
}

// SubscriptionHandler exposes codes and subscriptions.
type SubscriptionHandler struct {
	service SubscriptionUseCase
}

// NewSubscriptionHandler wires the subscription handler.
func NewSubscriptionHandler(service SubscriptionUseCase) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

// CreateCodeRequest is the admin payload for creating an access code.
type CreateCodeRequest struct {
	ChannelID string     `json:"channel_id" binding:"required"`
	UserID    string     `json:"user_id"`
	MaxUses   *int       `json:"max_uses"`
	ExpiresAt *string    `json:"expires_at"`
}

// RedeemRequest is the member payload for redeeming a code.
type RedeemRequest struct {
	Code string `json:"code" binding:"required"`
}

// AssignRequest is the admin payload for granting a channel directly.
type AssignRequest struct {
	UserID    string  `json:"user_id" binding:"required"`
	ExpiresAt *string `json:"expires_at"`
}

// CreateCode godoc
// @Summary Create a subscription code
// @Description Create an access code for a channel. Omit user_id for a code any member can redeem.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCodeRequest true "Code payload"
// @Success 201 {object} response.Envelope{data=model.Code}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id}/codes [post]
func (h *SubscriptionHandler) CreateCode(c *gin.Context) {
	channelID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	adminID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req CreateCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	input, err := buildCodeInput(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	input.ChannelID = channelID

	code, err := h.service.CreateCode(c.Request.Context(), adminID, input)
	if err != nil {
		h.handleCodeError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "subscription code created successfully", code)
}

// ListCodes godoc
// @Summary List subscription codes for a channel
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=[]model.Code}
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id}/codes [get]
func (h *SubscriptionHandler) ListCodes(c *gin.Context) {
	channelID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	codes, err := h.service.ListCodes(c.Request.Context(), channelID)
	if err != nil {
		h.handleCodeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "subscription codes retrieved successfully", codes)
}

// RevokeCode godoc
// @Summary Revoke a subscription code
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "Code ID"
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/subscription-codes/{id} [delete]
func (h *SubscriptionHandler) RevokeCode(c *gin.Context) {
	codeID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.service.RevokeCode(c.Request.Context(), codeID); err != nil {
		h.handleCodeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "subscription code revoked successfully", nil)
}

// Redeem godoc
// @Summary Redeem a subscription code
// @Description Subscribe the authenticated member to the channel behind the code. Idempotent when already subscribed.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body RedeemRequest true "Redemption payload"
// @Success 200 {object} response.Envelope{data=model.Subscription}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/subscriptions/redeem [post]
func (h *SubscriptionHandler) Redeem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req RedeemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	subscription, err := h.service.Redeem(c.Request.Context(), req.Code, userID)
	if err != nil {
		h.handleSubscriptionError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "subscription successful", subscription)
}

// Assign godoc
// @Summary Assign a channel to a member
// @Description Grant the authenticated member access to a channel without a code.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param channelID path string true "Channel ID"
// @Param request body AssignRequest true "Assignment payload"
// @Success 201 {object} response.Envelope{data=model.Subscription}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id}/subscriptions [post]
func (h *SubscriptionHandler) Assign(c *gin.Context) {
	channelID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var req AssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		response.BadRequest(c, "user_id must be a valid UUID")
		return
	}

	expiresAt, err := parseOptionalTime(req.ExpiresAt)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	subscription, err := h.service.Assign(c.Request.Context(), channelID, userID, expiresAt)
	if err != nil {
		h.handleSubscriptionError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "channel assigned successfully", subscription)
}

// RevokeSubscription godoc
// @Summary Revoke a channel subscription
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param channelID path string true "Channel ID"
// @Param userID query string true "Member user ID"
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id}/subscriptions [delete]
func (h *SubscriptionHandler) RevokeSubscription(c *gin.Context) {
	channelID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	userID, err := uuid.Parse(c.Query("user_id"))
	if err != nil {
		response.BadRequest(c, "user_id must be a valid UUID")
		return
	}

	if err := h.service.Revoke(c.Request.Context(), userID, channelID); err != nil {
		h.handleSubscriptionError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "subscription revoked successfully", nil)
}

// ListMySubscriptions godoc
// @Summary List my subscriptions
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=[]model.SubscriptionWithChannel}
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/subscriptions [get]
func (h *SubscriptionHandler) ListMySubscriptions(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	subscriptions, err := h.service.ListSubscriptions(c.Request.Context(), userID)
	if err != nil {
		h.handleSubscriptionError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "subscriptions retrieved successfully", subscriptions)
}

// ListChannelSubscriptions godoc
// @Summary List subscribers of a channel
// @Tags Subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "Channel ID"
// @Success 200 {object} response.Envelope{data=[]model.SubscriptionWithChannel}
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id}/subscriptions [get]
func (h *SubscriptionHandler) ListChannelSubscriptions(c *gin.Context) {
	channelID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	subscriptions, err := h.service.ListChannelSubscriptions(c.Request.Context(), channelID)
	if err != nil {
		h.handleSubscriptionError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "channel subscribers retrieved successfully", subscriptions)
}

func buildCodeInput(req CreateCodeRequest) (service.CodeInput, error) {
	channelID, err := uuid.Parse(req.ChannelID)
	if err != nil {
		return service.CodeInput{}, errors.New("channel_id must be a valid UUID")
	}

	input := service.CodeInput{ChannelID: channelID}

	if req.UserID != "" {
		userID, err := uuid.Parse(req.UserID)
		if err != nil {
			return service.CodeInput{}, errors.New("user_id must be a valid UUID")
		}
		input.UserID = &userID
	}

	maxUses := defaultMaxUses
	if req.MaxUses != nil {
		maxUses = *req.MaxUses
	}
	input.MaxUses = maxUses

	if req.ExpiresAt != nil {
		expiresAt, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return service.CodeInput{}, errors.New("expires_at must be a valid RFC3339 timestamp")
		}
		input.ExpiresAt = &expiresAt
	}

	return input, nil
}

func parseOptionalTime(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, *value)
	if err != nil {
		return nil, errors.New("expires_at must be a valid RFC3339 timestamp")
	}

	return &parsed, nil
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		response.BadRequest(c, "invalid "+name)
		return uuid.Nil, false
	}

	return id, true
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	identity, exists := middleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return uuid.Nil, false
	}

	return identity.UserID, true
}

const defaultMaxUses = 1

func (h *SubscriptionHandler) handleCodeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrCodeNotFound),
		errors.Is(err, model.ErrInvalidCode),
		errors.Is(err, model.ErrInvalidMaxUses),
		errors.Is(err, model.ErrInvalidExpiry):
		response.BadRequest(c, err.Error())

	case errors.Is(err, model.ErrDuplicateCode),
		errors.Is(err, model.ErrSubscriptionAlreadyActive):
		logging.FromContext(c.Request.Context()).Warn(
			"subscription conflict",
			"reason", err.Error(),
		)
		response.Conflict(c, err.Error())

	case errors.Is(err, model.ErrChannelInactive),
		errors.Is(err, model.ErrUserNotFound):
		response.Conflict(c, err.Error())

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process subscription code",
			"error", err,
		)
		response.InternalServerError(c, "failed to process subscription code")
	}
}

func (h *SubscriptionHandler) handleSubscriptionError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrInvalidCode):
		response.BadRequest(c, err.Error())

	case errors.Is(err, model.ErrCodeNotFound),
		errors.Is(err, model.ErrSubscriptionNotFound):
		response.NotFound(c, err.Error())

	case errors.Is(err, model.ErrCodeExpired),
		errors.Is(err, model.ErrCodeRevoked),
		errors.Is(err, model.ErrCodeExhausted),
		errors.Is(err, model.ErrCodeNotForUser),
		errors.Is(err, model.ErrChannelInactive),
		errors.Is(err, model.ErrUserNotFound):
		response.Conflict(c, err.Error())

	case errors.Is(err, model.ErrSubscriptionAlreadyActive):
		response.Success(c, http.StatusOK, "already subscribed to this channel", nil)

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process subscription",
			"error", err,
		)
		response.InternalServerError(c, "failed to process subscription")
	}
}

var _ = strconv.Itoa