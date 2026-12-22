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
	strategy        *mt5Model.Strategy
	symbol          *mt5Model.StrategySymbol
	err             error
	lastUser        uuid.UUID
	lastAccountID   uuid.UUID
	lastStrategyID  uuid.UUID
	lastSymbolID    uuid.UUID
	lastInput       service.CreateStrategyInput
	lastSymbolInput service.StrategySymbolInput
}

func (f *fakeStrategyUseCase) Create(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
	input service.CreateStrategyInput,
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

	return []*mt5Model.Strategy{f.strategy}, nil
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
	input service.UpdateStrategyInput,
) (*mt5Model.Strategy, error) {
	f.lastUser = userID
	f.lastStrategyID = id

	return f.strategy, f.err
}

func (f *fakeStrategyUseCase) AddSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	input service.StrategySymbolInput,
) (*mt5Model.StrategySymbol, error) {
	f.lastUser = userID
	f.lastStrategyID = strategyID
	f.lastSymbolInput = input

	return f.symbol, f.err
}

func (f *fakeStrategyUseCase) DeleteSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	symbolID uuid.UUID,
) error {
	f.lastUser = userID
	f.lastStrategyID = strategyID
	f.lastSymbolID = symbolID

	return f.err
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
		strategies.POST("/:id/symbols", handler.AddSymbol)
		strategies.DELETE("/:id/symbols/:symbol_id", handler.DeleteSymbol)
		strategies.DELETE("/:id", handler.Delete)
	}

	return router
}

func validStrategyPayload() map[string]any {
	return map[string]any{
		"name":        "Scalper Strategy",
		"description": "My strategy",
		"symbols": []map[string]any{
			{
				"symbol":        "XAUUSD",
				"broker_symbol": "XAUUSDc",
				"enabled":       true,
				"direction":     "long",
				"lot":           0.01,
				"tp_mode":       "pips",
				"tp_value":      300,
				"sl_mode":       "percentage",
				"sl_value":      0.1,
			},
		},
	}
}

func TestCreateStrategyHandlerSuccess(t *testing.T) {
	strategy := &mt5Model.Strategy{
		ID:        uuid.New(),
		AccountID: uuid.New(),
		Name:      "Scalper Strategy",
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

	if len(useCase.lastInput.Symbols) != 1 {
		t.Fatalf("expected 1 symbol, got %d", len(useCase.lastInput.Symbols))
	}

	symbol := useCase.lastInput.Symbols[0]
	if symbol.Direction == nil || *symbol.Direction != "long" {
		t.Fatalf("expected direction long, got %v", symbol.Direction)
	}

	if symbol.TPValue == nil || *symbol.TPValue != 300 {
		t.Fatalf("expected tp_value 300, got %v", symbol.TPValue)
	}
}

func TestCreateStrategyHandlerInvalidBody(t *testing.T) {
	router := setupStrategyRouter(t, &fakeStrategyUseCase{})

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts/"+uuid.New().String()+"/strategies",
		"valid-token",
		map[string]any{"description": "missing name"},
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

func TestAddSymbolHandlerSuccess(t *testing.T) {
	useCase := &fakeStrategyUseCase{
		symbol: &mt5Model.StrategySymbol{ID: uuid.New()},
	}
	router := setupStrategyRouter(t, useCase)

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/strategies/"+uuid.New().String()+"/symbols",
		"valid-token",
		map[string]any{
			"symbol":        "NASDAQ",
			"broker_symbol": "NAS100",
			"enabled":       true,
			"direction":     "short",
			"lot":           0.05,
		},
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body)
	}

	if useCase.lastSymbolInput.Direction == nil || *useCase.lastSymbolInput.Direction != "short" {
		t.Fatalf("expected direction short, got %v", useCase.lastSymbolInput.Direction)
	}
}

func TestAddSymbolHandlerDuplicate(t *testing.T) {
	router := setupStrategyRouter(t, &fakeStrategyUseCase{err: service.ErrStrategySymbolAlreadyExists})

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/strategies/"+uuid.New().String()+"/symbols",
		"valid-token",
		map[string]any{
			"symbol":        "XAUUSD",
			"broker_symbol": "XAUUSDc",
			"lot":           0.01,
		},
	)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestDeleteSymbolHandler(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "success", err: nil, want: http.StatusOK},
		{name: "last symbol", err: service.ErrStrategyLastSymbol, want: http.StatusConflict},
		{name: "not found", err: service.ErrStrategySymbolNotFound, want: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := setupStrategyRouter(t, &fakeStrategyUseCase{err: test.err})

			recorder := performRequest(
				router,
				http.MethodDelete,
				"/api/v1/metatrader/strategies/"+uuid.New().String()+"/symbols/"+uuid.New().String(),
				"valid-token",
				nil,
			)

			if recorder.Code != test.want {
				t.Fatalf("expected %d, got %d: %s", test.want, recorder.Code, recorder.Body)
			}
		})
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
