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
	Create(ctx context.Context, userID uuid.UUID, accountID uuid.UUID, input service.CreateStrategyInput) (*model.Strategy, error)
	List(ctx context.Context, userID uuid.UUID, accountID uuid.UUID) ([]*model.Strategy, error)
	Get(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*model.Strategy, error)
	Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, input service.UpdateStrategyInput) (*model.Strategy, error)
	AddSymbol(ctx context.Context, userID uuid.UUID, strategyID uuid.UUID, input service.StrategySymbolInput) (*model.StrategySymbol, error)
	DeleteSymbol(ctx context.Context, userID uuid.UUID, strategyID uuid.UUID, symbolID uuid.UUID) error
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

type StrategySymbolRequest struct {
	Symbol       string   `json:"symbol" binding:"required"`
	BrokerSymbol string   `json:"broker_symbol" binding:"required"`
	Enabled      bool     `json:"enabled"`
	Direction    *string  `json:"direction"`
	Lot          float64  `json:"lot"`
	TPMode       *string  `json:"tp_mode"`
	TPValue      *float64 `json:"tp_value"`
	SLMode       *string  `json:"sl_mode"`
	SLValue      *float64 `json:"sl_value"`
}

type CreateStrategyRequest struct {
	Name        string                  `json:"name" binding:"required"`
	Description *string                 `json:"description"`
	Symbols     []StrategySymbolRequest `json:"symbols" binding:"required,min=1,dive"`
}

type UpdateStrategyRequest struct {
	Name        string                  `json:"name" binding:"required"`
	Description *string                 `json:"description"`
	Symbols     []StrategySymbolRequest `json:"symbols" binding:"required,min=1,dive"`
}

// Create godoc
// @Summary Create a MetaTrader strategy
// @Description Create a strategy with per-symbol configuration for one MetaTrader account owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "MetaTrader Account ID"
// @Param request body CreateStrategyRequest true "Strategy payload"
// @Success 201 {object} response.Envelope{data=model.Strategy}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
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

	var req CreateStrategyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	strategy, err := h.strategyService.Create(
		c.Request.Context(),
		userID,
		accountID,
		createStrategyInput(req),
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
// @Summary List MetaTrader strategies
// @Description List all strategies for one MetaTrader account owned by the authenticated user.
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
// @Summary Get a MetaTrader strategy
// @Description Get one strategy owned by the authenticated user.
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
// @Summary Update a MetaTrader strategy
// @Description Update strategy fields and replace its per-symbol configuration. Only the owner may update.
// @Tags MetaTrader Strategies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Strategy ID"
// @Param request body UpdateStrategyRequest true "Strategy update payload"
// @Success 200 {object} response.Envelope{data=model.Strategy}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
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

	var req UpdateStrategyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	strategy, err := h.strategyService.Update(
		c.Request.Context(),
		userID,
		strategyID,
		updateStrategyInput(req),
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

// AddSymbol godoc
// @Summary Add a symbol to a MetaTrader strategy
// @Description Add one symbol configuration to an existing strategy owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Strategy ID"
// @Param request body StrategySymbolRequest true "Strategy symbol payload"
// @Success 201 {object} response.Envelope{data=model.StrategySymbol}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/strategies/{id}/symbols [post]
func (h *StrategyHandler) AddSymbol(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	strategyID, ok := parseStrategyID(c)
	if !ok {
		return
	}

	var req StrategySymbolRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}

	symbol, err := h.strategyService.AddSymbol(
		c.Request.Context(),
		userID,
		strategyID,
		strategySymbolInput(req),
	)
	if err != nil {
		h.handleStrategyError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader strategy symbol added",
		"strategy_id", strategyID,
		"symbol_id", symbol.ID,
	)

	response.Success(c, http.StatusCreated, "MetaTrader strategy symbol added successfully", symbol)
}

// DeleteSymbol godoc
// @Summary Delete a symbol from a MetaTrader strategy
// @Description Delete one symbol configuration from an existing strategy owned by the authenticated user.
// @Tags MetaTrader Strategies
// @Produce json
// @Security BearerAuth
// @Param id path string true "Strategy ID"
// @Param symbol_id path string true "Strategy Symbol ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/metatrader/strategies/{id}/symbols/{symbol_id} [delete]
func (h *StrategyHandler) DeleteSymbol(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	strategyID, ok := parseStrategyID(c)
	if !ok {
		return
	}

	symbolID, ok := parseStrategySymbolID(c)
	if !ok {
		return
	}

	if err := h.strategyService.DeleteSymbol(c.Request.Context(), userID, strategyID, symbolID); err != nil {
		h.handleStrategyError(c, err)
		return
	}

	logging.FromContext(c.Request.Context()).Info(
		"metatrader strategy symbol deleted",
		"strategy_id", strategyID,
		"symbol_id", symbolID,
	)

	response.Success(c, http.StatusOK, "MetaTrader strategy symbol deleted successfully", nil)
}

// Delete godoc
// @Summary Delete a MetaTrader strategy
// @Description Delete a strategy owned by the authenticated user. Its symbol configuration is deleted as well.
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

func parseStrategySymbolID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("symbol_id"))
	if err != nil {
		response.BadRequest(c, "invalid strategy symbol id")
		return uuid.Nil, false
	}

	return id, true
}

func createStrategyInput(req CreateStrategyRequest) service.CreateStrategyInput {
	return service.CreateStrategyInput{
		Name:        req.Name,
		Description: req.Description,
		Symbols:     strategySymbolInputs(req.Symbols),
	}
}

func updateStrategyInput(req UpdateStrategyRequest) service.UpdateStrategyInput {
	return service.UpdateStrategyInput{
		Name:        req.Name,
		Description: req.Description,
		Symbols:     strategySymbolInputs(req.Symbols),
	}
}

func strategySymbolInputs(symbols []StrategySymbolRequest) []service.StrategySymbolInput {
	inputs := make([]service.StrategySymbolInput, 0, len(symbols))

	for _, symbol := range symbols {
		inputs = append(inputs, strategySymbolInput(symbol))
	}

	return inputs
}

func strategySymbolInput(symbol StrategySymbolRequest) service.StrategySymbolInput {
	return service.StrategySymbolInput{
		Symbol:       symbol.Symbol,
		BrokerSymbol: symbol.BrokerSymbol,
		Enabled:      symbol.Enabled,
		Direction:    symbol.Direction,
		Lot:          symbol.Lot,
		TPMode:       symbol.TPMode,
		TPValue:      symbol.TPValue,
		SLMode:       symbol.SLMode,
		SLValue:      symbol.SLValue,
	}
}

func (h *StrategyHandler) handleStrategyError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrStrategyNameRequired),
		errors.Is(err, service.ErrStrategyNameTooLong),
		errors.Is(err, service.ErrStrategySymbolsRequired),
		errors.Is(err, service.ErrStrategySymbolRequired),
		errors.Is(err, service.ErrStrategySymbolTooLong),
		errors.Is(err, service.ErrStrategySymbolHasSpaces),
		errors.Is(err, service.ErrStrategySymbolDuplicate),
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
		errors.Is(err, service.ErrStrategySLValueInvalid):

		response.BadRequest(c, err.Error())

	case errors.Is(err, service.ErrAccountNotFound),
		errors.Is(err, service.ErrStrategyNotFound),
		errors.Is(err, service.ErrStrategySymbolNotFound):

		response.NotFound(c, err.Error())

	case errors.Is(err, service.ErrStrategySymbolAlreadyExists),
		errors.Is(err, service.ErrStrategyLastSymbol):
		response.Conflict(c, err.Error())

	default:
		logging.FromContext(c.Request.Context()).Error(
			"failed to process metatrader strategy",
			"error", err,
		)

		response.InternalServerError(c, "failed to process metatrader strategy")
	}
}
