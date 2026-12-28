package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	httpMiddleware "github.com/andreyaici3/forex-qfa-3/internal/http/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/andreyaici3/forex-qfa-3/internal/signal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeSignalUseCase struct {
	result    *service.IngestResult
	signals   []*model.Signal
	signal    *model.Signal
	hits      []*model.SignalTPHit
	err       error
	called    bool
	lastInput service.IngestInput
	lastID    uuid.UUID
	lastList  [4]any
}

func (f *fakeSignalUseCase) Ingest(ctx context.Context, input service.IngestInput) (*service.IngestResult, error) {
	f.called = true
	f.lastInput = input
	return f.result, f.err
}

func (f *fakeSignalUseCase) List(ctx context.Context, status string, symbol string, chatID string, limit int) ([]*model.Signal, error) {
	f.lastList = [4]any{status, symbol, chatID, limit}
	return f.signals, f.err
}

func (f *fakeSignalUseCase) Get(ctx context.Context, id uuid.UUID) (*model.Signal, []*model.SignalTPHit, error) {
	f.lastID = id
	return f.signal, f.hits, f.err
}

func newSignalTestEngine(useCase SignalUseCase, apiKey string, allowedChatID ...string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewSignalHandler(useCase, allowedChatID...)
	router.POST("/api/v1/signals/ingest", httpMiddleware.APIKey("X-API-KEY", apiKey), handler.Ingest)
	router.GET("/api/v1/admin/signals", handler.List)
	router.GET("/api/v1/admin/signals/:id", handler.Get)
	return router
}

func performSignalRequest(router *gin.Engine, method, path, apiKey string, body any) *httptest.ResponseRecorder {
	var payload bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&payload).Encode(body)
	}

	req := httptest.NewRequest(method, path, &payload)
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("X-API-KEY", apiKey)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestIngestRequiresAPIKey(t *testing.T) {
	router := newSignalTestEngine(&fakeSignalUseCase{
		result: &service.IngestResult{Action: "entry_created", Signal: &model.Signal{ID: uuid.New()}},
	}, "secret-key")

	payload := map[string]any{
		"symbol":      "NASDAQ",
		"zone":        "Buy Zone: 27550 - 27528.5",
		"direction":   "Buy",
		"take_profit": "Target: 27571.5 - 27592.9",
		"chat_id":     "1234567890",
	}

	for _, test := range []struct {
		name string
		key  string
		want int
	}{
		{name: "missing key", key: "", want: http.StatusUnauthorized},
		{name: "wrong key", key: "wrong", want: http.StatusUnauthorized},
		{name: "correct key", key: "secret-key", want: http.StatusCreated},
	} {
		t.Run(test.name, func(t *testing.T) {
			rec := performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", test.key, payload)
			if rec.Code != test.want {
				t.Fatalf("expected %d, got %d: %s", test.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestIngestEntrySuccess(t *testing.T) {
	signal := &model.Signal{ID: uuid.New(), Symbol: "NASDAQ", Direction: model.DirectionSell}
	useCase := &fakeSignalUseCase{
		result: &service.IngestResult{Action: "entry_created", Signal: signal},
	}
	router := newSignalTestEngine(useCase, "secret-key")

	rec := performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", "secret-key", map[string]any{
		"symbol":      "NASDAQ",
		"zone":        "Buy Zone: 27851.8 - 27873.3",
		"direction":   "Sell",
		"take_profit": "Target: 27830.4 - 27808.9",
		"chat_id":     "1234567890",
	})

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if useCase.lastInput.Symbol != "NASDAQ" || useCase.lastInput.Direction != "Sell" {
		t.Fatalf("unexpected input forwarded: %+v", useCase.lastInput)
	}
	if len(useCase.lastInput.RawPayload) == 0 {
		t.Fatal("expected raw payload forwarded")
	}
}

func TestIngestIgnoresDifferentChatID(t *testing.T) {
	useCase := &fakeSignalUseCase{
		result: &service.IngestResult{Action: "entry_created", Signal: &model.Signal{ID: uuid.New()}},
	}
	router := newSignalTestEngine(useCase, "secret-key", "1234567890")

	payload := map[string]any{
		"symbol":      "NASDAQ",
		"zone":        "Buy Zone: 27550 - 27528.5",
		"direction":   "Buy",
		"take_profit": "Target: 27571.5 - 27592.9",
		"chat_id":     "999999999",
	}
	rec := performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", "secret-key", payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for disallowed chat_id, got %d: %s", rec.Code, rec.Body.String())
	}
	if useCase.called {
		t.Fatal("service must not be called for disallowed chat_id")
	}

	payload["chat_id"] = "1234567890"
	rec = performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", "secret-key", payload)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for allowed chat_id, got %d: %s", rec.Code, rec.Body.String())
	}
	if !useCase.called {
		t.Fatal("service must be called for allowed chat_id")
	}
}

func TestIngestHitTPSuccess(t *testing.T) {
	hitPips := 66.3
	signal := &model.Signal{ID: uuid.New(), HitTPCount: 1}
	useCase := &fakeSignalUseCase{
		result: &service.IngestResult{
			Action: "tp_hit_recorded",
			Signal: signal,
			Hit:    &model.SignalTPHit{ID: uuid.New(), TPNumber: 1, Pips: &hitPips},
		},
	}
	router := newSignalTestEngine(useCase, "secret-key")

	rec := performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", "secret-key", map[string]any{
		"symbol":    "NASDAQ",
		"direction": "short",
		"chat_id":   "1234567890",
		"hit_tp":    "Profit : +66.3 PIPS",
		"tp_index":  "1",
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if useCase.lastInput.HitTP != "Profit : +66.3 PIPS" {
		t.Fatalf("unexpected hit_tp forwarded: %q", useCase.lastInput.HitTP)
	}
	if useCase.lastInput.TPIndex != "1" {
		t.Fatalf("expected tp_index forwarded, got %q", useCase.lastInput.TPIndex)
	}
}

func TestIngestInvalidAndServiceErrors(t *testing.T) {
	tests := []struct {
		name string
		body any
		err  error
		want int
	}{
		{name: "invalid json body", body: "not-an-object", err: nil, want: http.StatusBadRequest},
		{name: "invalid input", body: map[string]any{"symbol": "NASDAQ"}, err: service.ErrInvalidInput, want: http.StatusBadRequest},
		{name: "active signal not found", body: map[string]any{"symbol": "NASDAQ", "direction": "short", "chat_id": "c", "hit_tp": "Profit : +1 PIPS"}, err: service.ErrActiveSignalNotFound, want: http.StatusNotFound},
		{name: "direction mismatch", body: map[string]any{"symbol": "NASDAQ", "direction": "long", "chat_id": "c", "hit_tp": "Profit : +1 PIPS"}, err: service.ErrSignalDirectionMismatch, want: http.StatusConflict},
		{name: "internal error", body: map[string]any{"symbol": "NASDAQ", "direction": "short", "chat_id": "c", "hit_tp": "Profit : +1 PIPS"}, err: errors.New("boom"), want: http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			useCase := &fakeSignalUseCase{err: test.err}
			router := newSignalTestEngine(useCase, "secret-key")

			rec := performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", "secret-key", test.body)
			if rec.Code != test.want {
				t.Fatalf("expected %d, got %d: %s", test.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestListAndGetSignalsHandlers(t *testing.T) {
	signal := &model.Signal{ID: uuid.New(), Symbol: "NASDAQ"}
	hit := &model.SignalTPHit{ID: uuid.New(), TPNumber: 1}
	useCase := &fakeSignalUseCase{signals: []*model.Signal{signal}, signal: signal, hits: []*model.SignalTPHit{hit}}
	router := newSignalTestEngine(useCase, "secret-key")

	listRec := performSignalRequest(router, http.MethodGet, "/api/v1/admin/signals?status=active&symbol=NASDAQ&limit=10", "", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listRec.Code, listRec.Body.String())
	}

	getRec := performSignalRequest(router, http.MethodGet, "/api/v1/admin/signals/"+signal.ID.String(), "", nil)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRec.Code, getRec.Body.String())
	}

	badRec := performSignalRequest(router, http.MethodGet, "/api/v1/admin/signals/not-a-uuid", "", nil)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", badRec.Code)
	}
}

func TestSignalHandlerNotConfiguredKey(t *testing.T) {
	router := newSignalTestEngine(&fakeSignalUseCase{}, "")
	rec := performSignalRequest(router, http.MethodPost, "/api/v1/signals/ingest", "anything", map[string]any{})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", rec.Code, rec.Body.String())
	}
}
