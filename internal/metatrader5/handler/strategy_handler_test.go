package handler

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	mt5Model "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeStrategyUseCase struct {
	strategy       *mt5Model.Strategy
	strategies     []*mt5Model.Strategy
	err            error
	lastUser       uuid.UUID
	lastAccountID  uuid.UUID
	lastStrategyID uuid.UUID
	lastInput      service.StrategyInput
}

func (f *fakeStrategyUseCase) Create(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
	input service.StrategyInput,
) (*mt5Model.Strategy, error) {
	f.lastUser = userID
	f.lastAccountID = accountID
	f.lastInput = input

	return f.strategy, f.err
}

func (f *fakeStrategyUseCase) List(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) ([]*mt5Model.Strategy, error) {
	f.lastUser = userID
	f.lastAccountID = accountID

	if f.err != nil {
		return nil, f.err
	}

	if f.strategies != nil {
		return f.strategies, nil
	}

	if f.strategy != nil {
		return []*mt5Model.Strategy{f.strategy}, nil
	}

	return []*mt5Model.Strategy{}, nil
}

func (f *fakeStrategyUseCase) Get(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*mt5Model.Strategy, error) {
	f.lastUser = userID
	f.lastStrategyID = id

	return f.strategy, f.err
}

func (f *fakeStrategyUseCase) Update(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
	input service.StrategyInput,
) (*mt5Model.Strategy, error) {
	f.lastUser = userID
	f.lastStrategyID = id
	f.lastInput = input

	return f.strategy, f.err
}

func (f *fakeStrategyUseCase) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) error {
	f.lastUser = userID
	f.lastStrategyID = id

	return f.err
}

func setupStrategyRouter(t *testing.T, useCase StrategyUseCase) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()
	handler := NewStrategyHandler(useCase)
	middleware := authMiddleware.NewAuthMiddleware(&staticValidator{
		userID: uuid.New(),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	accounts := router.Group("/api/v1/metatrader/accounts")
	accounts.Use(middleware.Authenticate())
	{
		accounts.POST("/:id/strategies", handler.Create)
		accounts.GET("/:id/strategies", handler.List)
	}

	strategies := router.Group("/api/v1/metatrader/strategies")
	strategies.Use(middleware.Authenticate())
	{
		strategies.GET("/:id", handler.Get)
		strategies.PUT("/:id", handler.Update)
		strategies.DELETE("/:id", handler.Delete)
	}

	return router
}

func validStrategyPayload() map[string]any {
	return map[string]any{
		"symbol":         "XAUUSD",
		"broker_symbol":  "XAUUSDc",
		"enabled":        true,
		"direction":      "long",
		"lot":            0.01,
		"exit_mode":      "tp_sl",
		"tp_mode":        "pips",
		"tp_value":       300,
		"sl_mode":        "percentage",
		"sl_value":       0.1,
		"opposite_close": true,
	}
}

func TestCreateStrategyHandlerSuccess(t *testing.T) {
	strategy := &mt5Model.Strategy{
		ID:        uuid.New(),
		AccountID: uuid.New(),
		Symbol:    "XAUUSD",
	}

	useCase := &fakeStrategyUseCase{strategy: strategy}
	router := setupStrategyRouter(t, useCase)

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts/"+strategy.AccountID.String()+"/strategies",
		"valid-token",
		validStrategyPayload(),
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body)
	}

	if useCase.lastAccountID != strategy.AccountID {
		t.Fatalf("expected account ID %s, got %s", strategy.AccountID, useCase.lastAccountID)
	}

	if useCase.lastInput.Symbol != "XAUUSD" {
		t.Fatalf("expected symbol XAUUSD, got %q", useCase.lastInput.Symbol)
	}

	if useCase.lastInput.Direction == nil || *useCase.lastInput.Direction != "long" {
		t.Fatalf("expected direction long, got %v", useCase.lastInput.Direction)
	}

	if useCase.lastInput.TPValue == nil || *useCase.lastInput.TPValue != 300 {
		t.Fatalf("expected tp_value 300, got %v", useCase.lastInput.TPValue)
	}

	if !useCase.lastInput.OppositeClose {
		t.Fatal("expected opposite_close true to be forwarded")
	}

	if useCase.lastInput.ExitMode == nil || *useCase.lastInput.ExitMode != "tp_sl" {
		t.Fatalf("expected exit_mode tp_sl, got %v", useCase.lastInput.ExitMode)
	}
}

func TestCreateStrategyHandlerTrailingPayload(t *testing.T) {
	strategy := &mt5Model.Strategy{
		ID:        uuid.New(),
		AccountID: uuid.New(),
		Symbol:    "XAUUSD",
	}

	useCase := &fakeStrategyUseCase{strategy: strategy}
	router := setupStrategyRouter(t, useCase)

	payload := map[string]any{
		"symbol":         "XAUUSD",
		"broker_symbol":  "XAUUSDc",
		"enabled":        true,
		"direction":      "both",
		"lot":            0.1,
		"exit_mode":      "trailing",
		"trail_mode":     "distance",
		"trail_unit":     "pips",
		"trail_distance": 50,
		"trail_step":     2,
		"opposite_close": true,
	}

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts/"+strategy.AccountID.String()+"/strategies",
		"valid-token",
		payload,
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body)
	}

	if useCase.lastInput.ExitMode == nil || *useCase.lastInput.ExitMode != "trailing" {
		t.Fatalf("expected exit_mode trailing, got %v", useCase.lastInput.ExitMode)
	}
	if useCase.lastInput.TrailMode == nil || *useCase.lastInput.TrailMode != "distance" {
		t.Fatalf("expected trail_mode distance, got %v", useCase.lastInput.TrailMode)
	}
	if useCase.lastInput.TrailUnit == nil || *useCase.lastInput.TrailUnit != "pips" {
		t.Fatalf("expected trail_unit pips, got %v", useCase.lastInput.TrailUnit)
	}
	if useCase.lastInput.TrailDistance == nil || *useCase.lastInput.TrailDistance != 50 {
		t.Fatalf("expected trail_distance 50, got %v", useCase.lastInput.TrailDistance)
	}
}

func TestCreateStrategyHandlerInvalidBody(t *testing.T) {
	router := setupStrategyRouter(t, &fakeStrategyUseCase{})

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts/"+uuid.New().String()+"/strategies",
		"valid-token",
		map[string]any{"symbol": "XAUUSD"},
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCreateStrategyHandlerDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "invalid direction", err: service.ErrStrategyDirectionInvalid, want: http.StatusBadRequest},
		{name: "duplicate", err: service.ErrStrategyAlreadyExists, want: http.StatusConflict},
		{name: "account not found", err: service.ErrAccountNotFound, want: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := setupStrategyRouter(t, &fakeStrategyUseCase{err: test.err})

			recorder := performRequest(
				router,
				http.MethodPost,
				"/api/v1/metatrader/accounts/"+uuid.New().String()+"/strategies",
				"valid-token",
				validStrategyPayload(),
			)

			if recorder.Code != test.want {
				t.Fatalf("expected %d, got %d: %s", test.want, recorder.Code, recorder.Body)
			}
		})
	}
}

func TestListStrategiesHandlerSuccess(t *testing.T) {
	strategy := &mt5Model.Strategy{ID: uuid.New()}
	router := setupStrategyRouter(t, &fakeStrategyUseCase{strategy: strategy})

	recorder := performRequest(
		router,
		http.MethodGet,
		"/api/v1/metatrader/accounts/"+uuid.New().String()+"/strategies",
		"valid-token",
		nil,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestGetStrategyHandlerNotFound(t *testing.T) {
	router := setupStrategyRouter(t, &fakeStrategyUseCase{err: service.ErrStrategyNotFound})

	recorder := performRequest(
		router,
		http.MethodGet,
		"/api/v1/metatrader/strategies/"+uuid.New().String(),
		"valid-token",
		nil,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}
}

func TestUpdateStrategyHandlerSuccess(t *testing.T) {
	strategy := &mt5Model.Strategy{ID: uuid.New()}
	useCase := &fakeStrategyUseCase{strategy: strategy}
	router := setupStrategyRouter(t, useCase)

	recorder := performRequest(
		router,
		http.MethodPut,
		"/api/v1/metatrader/strategies/"+strategy.ID.String(),
		"valid-token",
		validStrategyPayload(),
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	if useCase.lastStrategyID != strategy.ID {
		t.Fatalf("expected strategy ID %s, got %s", strategy.ID, useCase.lastStrategyID)
	}
}

func TestDeleteStrategyHandlerSuccess(t *testing.T) {
	router := setupStrategyRouter(t, &fakeStrategyUseCase{})

	recorder := performRequest(
		router,
		http.MethodDelete,
		"/api/v1/metatrader/strategies/"+uuid.New().String(),
		"valid-token",
		nil,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}
}
