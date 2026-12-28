package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type StrategyUseCase interface {
	Create(ctx context.Context, userID uuid.UUID, accountID uuid.UUID, input service.StrategyInput) (*model.Strategy, error)
	List(ctx context.Context, userID uuid.UUID, accountID uuid.UUID) ([]*model.Strategy, error)
	Get(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*model.Strategy, error)
	Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, input service.StrategyInput) (*model.Strategy, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
}

type StrategyHandler struct {
	strategyService StrategyUseCase
}

func NewStrategyHandler(strategyService StrategyUseCase) *StrategyHandler {
	return &StrategyHandler{
		strategyService: strategyService,
	}
}

// StrategyRequest is the per-symbol strategy configuration. One MT5 account
// stores one strategy per symbol.
type StrategyRequest struct {
	Symbol            string   `json:"symbol" binding:"required"`
	BrokerSymbol      string   `json:"broker_symbol" binding:"required"`
	Enabled           bool     `json:"enabled"`
	Direction         *string  `json:"direction" enums:"long,short,both"`
	Lot               float64  `json:"lot"`
	EntryMode         *string  `json:"entry_mode" enums:"market,pending"`
	EntryPriceRef     *string  `json:"entry_price_ref" enums:"zone_low,zone_high,zone_mid"`
	MaxSlippagePoints *int     `json:"max_slippage_points"`
	ExitMode          *string  `json:"exit_mode" enums:"tp_sl,trailing"`
	TPMode            *string  `json:"tp_mode" enums:"pips,percentage,index_tp"`
	TPValue           *float64 `json:"tp_value"`
	SLMode            *string  `json:"sl_mode" enums:"pips,percentage"`
	SLValue           *float64 `json:"sl_value"`
	TrailMode         *string  `json:"trail_mode" enums:"distance,step,bep"`
	TrailUnit         *string  `json:"trail_unit" enums:"points,pips"`
	TrailDistance     *float64 `json:"trail_distance"`
	TrailStep         *float64 `json:"trail_step"`
	TrailActivation   *float64 `json:"trail_activation"`
	TrailFloor        *float64 `json:"trail_floor"`
	TrailBETarget     *float64 `json:"trail_be_target"`
	TrailBEOffset     *float64 `json:"trail_be_offset"`
	OppositeClose     bool     `json:"opposite_close"`
}

// Create godoc
// @Summary Create a per-symbol strategy
// @Description Create one symbol strategy for a MetaTrader account owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "MetaTrader Account ID"
// @Param request body StrategyRequest true "Strategy payload"
// @Success 201 {object} response.Envelope{data=model.Strategy}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/strategies [post]
func (h *StrategyHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	var req StrategyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	strategy, err := h.strategyService.Create(
		c.Request.Context(),
		userID,
		accountID,
		strategyInput(req),
	)
	if err != nil {
		h.handleStrategyError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader strategy created",
		"strategy_id", strategy.ID,
		"account_id", accountID,
	)

	response.Success(c, http.StatusCreated, "MetaTrader strategy created successfully", strategy)
}

// List godoc
// @Summary List per-symbol strategies
// @Description List all symbol strategies for one MetaTrader account owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Produce json
// @Security BearerAuth
// @Param id path string true "MetaTrader Account ID"
// @Success 200 {object} response.Envelope{data=[]model.Strategy}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/accounts/{id}/strategies [get]
func (h *StrategyHandler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	accountID, ok := parseAccountID(c)
	if !ok {
		return
	}

	strategies, err := h.strategyService.List(c.Request.Context(), userID, accountID)
	if err != nil {
		h.handleStrategyError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader strategies retrieved successfully", strategies)
}

// Get godoc
// @Summary Get a per-symbol strategy
// @Description Get one symbol strategy owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Produce json
// @Security BearerAuth
// @Param id path string true "Strategy ID"
// @Success 200 {object} response.Envelope{data=model.Strategy}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/strategies/{id} [get]
func (h *StrategyHandler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	strategyID, ok := parseStrategyID(c)
	if !ok {
		return
	}

	strategy, err := h.strategyService.Get(c.Request.Context(), userID, strategyID)
	if err != nil {
		h.handleStrategyError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "MetaTrader strategy retrieved successfully", strategy)
}

// Update godoc
// @Summary Update a per-symbol strategy
// @Description Update one symbol strategy owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Strategy ID"
// @Param request body StrategyRequest true "Strategy update payload"
// @Success 200 {object} response.Envelope{data=model.Strategy}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/strategies/{id} [put]
func (h *StrategyHandler) Update(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	strategyID, ok := parseStrategyID(c)
	if !ok {
		return
	}

	var req StrategyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	strategy, err := h.strategyService.Update(
		c.Request.Context(),
		userID,
		strategyID,
		strategyInput(req),
	)
	if err != nil {
		h.handleStrategyError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader strategy updated",
		"strategy_id", strategy.ID,
	)

	response.Success(c, http.StatusOK, "MetaTrader strategy updated successfully", strategy)
}

// Delete godoc
// @Summary Delete a per-symbol strategy
// @Description Delete one symbol strategy owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Produce json
// @Security BearerAuth
// @Param id path string true "Strategy ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/strategies/{id} [delete]
func (h *StrategyHandler) Delete(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	strategyID, ok := parseStrategyID(c)
	if !ok {
		return
	}

	if err := h.strategyService.Delete(c.Request.Context(), userID, strategyID); err != nil {
		h.handleStrategyError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader strategy deleted",
		"strategy_id", strategyID,
	)

	response.Success(c, http.StatusOK, "MetaTrader strategy deleted successfully", nil)
}

func parseStrategyID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid strategy id")
		return uuid.Nil, false
	}

	return id, true
}

func strategyInput(req StrategyRequest) service.StrategyInput {
	return service.StrategyInput{
		Symbol:            req.Symbol,
		BrokerSymbol:      req.BrokerSymbol,
		Enabled:           req.Enabled,
		Direction:         req.Direction,
		Lot:               req.Lot,
		EntryMode:         req.EntryMode,
		EntryPriceRef:     req.EntryPriceRef,
		MaxSlippagePoints: req.MaxSlippagePoints,
		ExitMode:          req.ExitMode,
		TPMode:            req.TPMode,
		TPValue:           req.TPValue,
		SLMode:            req.SLMode,
		SLValue:           req.SLValue,
		TrailMode:         req.TrailMode,
		TrailUnit:         req.TrailUnit,
		TrailDistance:     req.TrailDistance,
		TrailStep:         req.TrailStep,
		TrailActivation:   req.TrailActivation,
		TrailFloor:        req.TrailFloor,
		TrailBETarget:     req.TrailBETarget,
		TrailBEOffset:     req.TrailBEOffset,
		OppositeClose:     req.OppositeClose,
	}
}

func (h *StrategyHandler) handleStrategyError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrStrategySymbolRequired),
		errors.Is(err, service.ErrStrategySymbolTooLong),
		errors.Is(err, service.ErrStrategySymbolHasSpaces),
		errors.Is(err, service.ErrBrokerSymbolRequired),
		errors.Is(err, service.ErrBrokerSymbolTooLong),
		errors.Is(err, service.ErrBrokerSymbolHasSpaces),
		errors.Is(err, service.ErrStrategyLotInvalid),
		errors.Is(err, service.ErrStrategyDirectionInvalid),
		errors.Is(err, service.ErrStrategyTPModeInvalid),
		errors.Is(err, service.ErrStrategyTPValueRequired),
		errors.Is(err, service.ErrStrategyTPValueUnexpected),
		errors.Is(err, service.ErrStrategyTPValueInvalid),
		errors.Is(err, service.ErrStrategyTPIndexInvalid),
		errors.Is(err, service.ErrStrategySLModeInvalid),
		errors.Is(err, service.ErrStrategySLValueRequired),
		errors.Is(err, service.ErrStrategySLValueUnexpected),
		errors.Is(err, service.ErrStrategySLValueInvalid),
		errors.Is(err, service.ErrStrategyExitModeInvalid),
		errors.Is(err, service.ErrStrategyTrailModeInvalid),
		errors.Is(err, service.ErrStrategyTrailUnitInvalid),
		errors.Is(err, service.ErrStrategyTrailDistanceRequired),
		errors.Is(err, service.ErrStrategyTrailDistanceInvalid),
		errors.Is(err, service.ErrStrategyTrailStepRequired),
		errors.Is(err, service.ErrStrategyTrailStepInvalid),
		errors.Is(err, service.ErrStrategyTrailBETargetRequired),
		errors.Is(err, service.ErrStrategyTrailBETargetInvalid),
		errors.Is(err, service.ErrStrategyTrailValueInvalid),
		errors.Is(err, service.ErrStrategyEntryModeInvalid),
		errors.Is(err, service.ErrStrategyEntryPriceRefRequired),
		errors.Is(err, service.ErrStrategyEntryPriceRefInvalid),
		errors.Is(err, service.ErrStrategyMaxSlippagePointsInvalid):

		response.BadRequest(c, err.Error())

	case errors.Is(err, service.ErrAccountNotFound),
		errors.Is(err, service.ErrStrategyNotFound):

		response.NotFound(c, err.Error())

	case errors.Is(err, service.ErrStrategyAlreadyExists):
		response.Conflict(c, err.Error())

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process metatrader strategy",
			"error", err,
		)

		response.InternalServerError(c, "failed to process metatrader strategy")
	}
}
