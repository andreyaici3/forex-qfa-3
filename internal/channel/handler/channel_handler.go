package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/channel/model"
	"github.com/andreyaici3/forex-qfa-3/internal/channel/service"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChannelUseCase interface {
	Create(ctx context.Context, userID uuid.UUID, input service.CreateChannelInput) (*model.Channel, error)
	List(ctx context.Context, limit, offset int) ([]*model.Channel, error)
	Get(ctx context.Context, id uuid.UUID) (*model.Channel, error)
	Update(ctx context.Context, id uuid.UUID, input service.UpdateChannelInput) (*model.Channel, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ChannelHandler struct {
	channelService ChannelUseCase
}

func NewChannelHandler(channelService ChannelUseCase) *ChannelHandler {
	return &ChannelHandler{
		channelService: channelService,
	}
}

type CreateChannelRequest struct {
	Name        string  `json:"name" binding:"required"`
	Slug        string  `json:"slug" binding:"required"`
	Description *string `json:"description"`
	TelegramID  *string `json:"telegram_id"`
	IsActive    *bool   `json:"is_active"`
}

type UpdateChannelRequest struct {
	Name        string  `json:"name" binding:"required"`
	Slug        string  `json:"slug" binding:"required"`
	Description *string `json:"description"`
	TelegramID  *string `json:"telegram_id"`
	IsActive    *bool   `json:"is_active"`
}

// Create godoc
// @Summary Create a channel
// @Description Create a new trading channel owned by the authenticated user.
// @Tags Channels
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateChannelRequest true "Channel payload"
// @Success 201 {object} response.Envelope{data=model.Channel}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels [post]
func (h *ChannelHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req CreateChannelRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	channel, err := h.channelService.Create(
		c.Request.Context(),
		userID,
		service.CreateChannelInput{
			Name:        req.Name,
			Slug:        req.Slug,
			Description: req.Description,
			TelegramID:  req.TelegramID,
			IsActive:    req.IsActive,
		},
	)
	if err != nil {
		h.handleChannelError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"channel created",
		"channel_id", channel.ID,
		"slug", channel.Slug,
	)

	response.Success(c, http.StatusCreated, "channel created successfully", channel)
}

// List godoc
// @Summary List channels
// @Description List channels with pagination.
// @Tags Channels
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (default 20, max 100)"
// @Param offset query int false "Offset (default 0)"
// @Success 200 {object} response.Envelope{data=[]model.Channel}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels [get]
func (h *ChannelHandler) List(c *gin.Context) {
	limit, ok := queryInt(c, "limit")
	if !ok {
		return
	}

	offset, ok := queryInt(c, "offset")
	if !ok {
		return
	}

	channels, err := h.channelService.List(
		c.Request.Context(),
		limit,
		offset,
	)
	if err != nil {
		h.handleChannelError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "channels retrieved successfully", channels)
}

// Get godoc
// @Summary Get a channel
// @Description Get one channel by ID.
// @Tags Channels
// @Produce json
// @Security BearerAuth
// @Param id path string true "Channel ID"
// @Success 200 {object} response.Envelope{data=model.Channel}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id} [get]
func (h *ChannelHandler) Get(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

	channel, err := h.channelService.Get(c.Request.Context(), channelID)
	if err != nil {
		h.handleChannelError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "channel retrieved successfully", channel)
}

// Update godoc
// @Summary Update a channel
// @Description Update editable fields of a channel.
// @Tags Channels
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Channel ID"
// @Param request body UpdateChannelRequest true "Channel update payload"
// @Success 200 {object} response.Envelope{data=model.Channel}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id} [put]
func (h *ChannelHandler) Update(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

	var req UpdateChannelRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	channel, err := h.channelService.Update(
		c.Request.Context(),
		channelID,
		service.UpdateChannelInput{
			Name:        req.Name,
			Slug:        req.Slug,
			Description: req.Description,
			TelegramID:  req.TelegramID,
			IsActive:    req.IsActive,
		},
	)
	if err != nil {
		h.handleChannelError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"channel updated",
		"channel_id", channel.ID,
		"slug", channel.Slug,
		"is_active", channel.IsActive,
	)

	response.Success(c, http.StatusOK, "channel updated successfully", channel)
}

// Delete godoc
// @Summary Delete a channel
// @Description Delete a channel by ID.
// @Tags Channels
// @Produce json
// @Security BearerAuth
// @Param id path string true "Channel ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/channels/{id} [delete]
func (h *ChannelHandler) Delete(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

	if err := h.channelService.Delete(
		c.Request.Context(),
		channelID,
	); err != nil {
		h.handleChannelError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"channel deleted",
		"channel_id", channelID,
	)

	response.Success(c, http.StatusOK, "channel deleted successfully", nil)
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	identity, exists := authMiddleware.GetUserIdentity(c)
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return uuid.Nil, false
	}

	return identity.UserID, true
}

func parseChannelID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid channel id")
		return uuid.Nil, false
	}

	return id, true
}

func queryInt(c *gin.Context, key string) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return 0, true
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		response.BadRequest(c, key+" must be an integer")
		return 0, false
	}

	return value, true
}

func (h *ChannelHandler) handleChannelError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNameRequired),
		errors.Is(err, service.ErrNameTooLong),
		errors.Is(err, service.ErrSlugRequired),
		errors.Is(err, service.ErrSlugTooLong),
		errors.Is(err, service.ErrSlugInvalid),
		errors.Is(err, service.ErrTelegramIDTooLong):

		response.BadRequest(c, err.Error())

	case errors.Is(err, service.ErrSlugAlreadyExists),
		errors.Is(err, service.ErrTelegramIDAlreadyExists):

		logging.FromContext(c.Request.Context()).Warn(
			"channel conflict",
			"reason", err.Error(),
		)

		response.Conflict(c, err.Error())

	case errors.Is(err, service.ErrChannelNotFound):
		response.NotFound(c, err.Error())

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process channel",
			"error", err,
		)

		response.InternalServerError(c, "failed to process channel")
	}
}
