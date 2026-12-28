package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	authModel "github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	authToken "github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	mt5Model "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type roleValidator struct {
	role authModel.Role
}

func (v *roleValidator) Validate(tokenString string) (*authToken.Claims, error) {
	if tokenString != "valid-token" {
		return nil, errors.New("invalid token")
	}

	return &authToken.Claims{
		Role: v.role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: uuid.New().String(),
		},
	}, nil
}

type fakeBridgeUseCase struct {
	bridge   *mt5Model.Bridge
	secrets  *service.BridgeSecrets
	health   *mt5Model.BridgeHealth
	balance  *mt5Model.BridgeAccountInfo
	env      string
	err      error
	lastID   uuid.UUID
	lastHost string
}

func (f *fakeBridgeUseCase) Create(
	ctx context.Context,
	accountID uuid.UUID,
	input service.BridgeInput,
) (*mt5Model.Bridge, *service.BridgeSecrets, error) {
	f.lastID = accountID
	f.lastHost = input.Host

	return f.bridge, f.secrets, f.err
}

func (f *fakeBridgeUseCase) Get(ctx context.Context, accountID uuid.UUID) (*mt5Model.Bridge, error) {
	f.lastID = accountID

	return f.bridge, f.err
}

func (f *fakeBridgeUseCase) Update(
	ctx context.Context,
	accountID uuid.UUID,
	input service.BridgeInput,
) (*mt5Model.Bridge, error) {
	f.lastID = accountID
	f.lastHost = input.Host

	return f.bridge, f.err
}

func (f *fakeBridgeUseCase) Delete(ctx context.Context, accountID uuid.UUID) error {
	f.lastID = accountID

	return f.err
}

func (f *fakeBridgeUseCase) ListAll(ctx context.Context) ([]*mt5Model.Bridge, error) {
	return []*mt5Model.Bridge{f.bridge}, f.err
}

func (f *fakeBridgeUseCase) RotateAPIKey(
	ctx context.Context,
	accountID uuid.UUID,
) (*service.BridgeSecrets, error) {
	f.lastID = accountID

	return f.secrets, f.err
}

func (f *fakeBridgeUseCase) MemberCheckHealth(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) (*mt5Model.Bridge, *mt5Model.BridgeHealth, error) {
	f.lastID = accountID
	return f.bridge, f.health, f.err
}

func (f *fakeBridgeUseCase) MemberCheckAccount(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) (*mt5Model.Bridge, *mt5Model.BridgeAccountInfo, error) {
	f.lastID = accountID
	return f.bridge, f.balance, f.err
}

func (f *fakeBridgeUseCase) RenderEnv(ctx context.Context, accountID uuid.UUID) (string, error) {
	f.lastID = accountID

	return f.env, f.err
}

func (f *fakeBridgeUseCase) CheckStatus(
	ctx context.Context,
	accountID uuid.UUID,
) (*mt5Model.BridgeHealth, error) {
	f.lastID = accountID

	return f.health, f.err
}

func (f *fakeBridgeUseCase) CheckBalance(
	ctx context.Context,
	accountID uuid.UUID,
) (*mt5Model.BridgeAccountInfo, error) {
	f.lastID = accountID

	return f.balance, f.err
}

func setupBridgeRouter(t *testing.T, useCase BridgeUseCase, role authModel.Role) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()

	handler := NewBridgeHandler(useCase)
	middleware := authMiddleware.NewAuthMiddleware(&roleValidator{role: role}, nil)

	bridges := router.Group("/api/v1/metatrader/accounts/:id/bridge")
	bridges.Use(
		middleware.Authenticate(),
		middleware.RequireRole(authModel.RoleAdmin),
	)
	{
		bridges.POST("", handler.Create)
		bridges.GET("", handler.Get)
		bridges.PUT("", handler.Update)
		bridges.DELETE("", handler.Delete)
		bridges.POST("/rotate-key", handler.RotateAPIKey)
		bridges.GET("/env", handler.DownloadEnv)
		bridges.GET("/status", handler.CheckStatus)
		bridges.GET("/balance", handler.CheckBalance)
	}

	return router
}

func bridgePath(accountID uuid.UUID, suffix string) string {
	return "/api/v1/metatrader/accounts/" + accountID.String() + "/bridge" + suffix
}

func TestCreateBridgeHandlerSuccess(t *testing.T) {
	accountID := uuid.New()
	useCase := &fakeBridgeUseCase{
		bridge:  &mt5Model.Bridge{ID: uuid.New(), AccountID: accountID, Host: "host-a", Port: 8050},
		secrets: &service.BridgeSecrets{APIKey: "api-key-plaintext"},
	}

	router := setupBridgeRouter(t, useCase, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodPost, bridgePath(accountID, ""), "valid-token", map[string]any{
		"host": "host-a",
		"port": 8050,
	})

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body)
	}

	if useCase.lastID != accountID || useCase.lastHost != "host-a" {
		t.Fatalf("expected account ID and host forwarded, got %s / %q", useCase.lastID, useCase.lastHost)
	}

	body := recorder.Body.String()
	if !containsAll(body, "api_key", "api-key-plaintext", "bridge") {
		t.Fatalf("expected api_key and bridge in response, got %s", body)
	}
}

func TestBridgeRequiresAdmin(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{}, authModel.RoleMember)

	recorder := performRequest(router, http.MethodGet, bridgePath(uuid.New(), ""), "valid-token", nil)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member, got %d", recorder.Code)
	}
}

func TestBridgeRequiresAuthentication(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodGet, bridgePath(uuid.New(), ""), "", nil)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}
}

func TestCreateBridgeHandlerInvalidBody(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodPost, bridgePath(uuid.New(), ""), "valid-token", map[string]any{
		"host": "host-a",
	})

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCreateBridgeHandlerInvalidAccountID(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodPost, "/api/v1/metatrader/accounts/not-a-uuid/bridge", "valid-token", map[string]any{
		"host": "host-a",
		"port": 8050,
	})

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestBridgeHandlerErrorMapping(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "account not found", err: service.ErrAccountNotFound, want: http.StatusNotFound},
		{name: "bridge not found", err: service.ErrBridgeNotFound, want: http.StatusNotFound},
		{name: "host port taken", err: service.ErrHostPortTaken, want: http.StatusConflict},
		{name: "bridge already exists", err: service.ErrBridgeAlreadyExists, want: http.StatusConflict},
		{name: "host required", err: service.ErrHostRequired, want: http.StatusBadRequest},
		{name: "port invalid", err: service.ErrPortInvalid, want: http.StatusBadRequest},
		{name: "bridge unreachable", err: service.ErrBridgeUnreachable, want: http.StatusBadGateway},
		{name: "bridge auth failed", err: service.ErrBridgeAuthFailed, want: http.StatusBadGateway},
		{name: "bridge bad response", err: service.ErrBridgeBadResponse, want: http.StatusBadGateway},
		{name: "unexpected", err: errors.New("boom"), want: http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := setupBridgeRouter(t, &fakeBridgeUseCase{err: test.err}, authModel.RoleAdmin)

			recorder := performRequest(router, http.MethodGet, bridgePath(uuid.New(), "/status"), "valid-token", nil)

			if recorder.Code != test.want {
				t.Fatalf("expected %d, got %d: %s", test.want, recorder.Code, recorder.Body)
			}
		})
	}
}

func TestGetBridgeHandlerSuccess(t *testing.T) {
	accountID := uuid.New()
	router := setupBridgeRouter(t, &fakeBridgeUseCase{
		bridge: &mt5Model.Bridge{ID: uuid.New(), AccountID: accountID, Host: "host-a", Port: 8050},
	}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodGet, bridgePath(accountID, ""), "valid-token", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}

func TestRotateKeyHandlerSuccess(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{
		secrets: &service.BridgeSecrets{APIKey: "new-key"},
	}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodPost, bridgePath(uuid.New(), "/rotate-key"), "valid-token", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if !containsAll(recorder.Body.String(), "new-key") {
		t.Fatalf("expected new key in response, got %s", recorder.Body)
	}
}

func TestDownloadEnvHandler(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{
		env: "MT5_HOST=0.0.0.0\nMT5_MODE=production\n",
	}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodGet, bridgePath(uuid.New(), "/env"), "valid-token", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if contentType := recorder.Header().Get("Content-Type"); contentType != "text/plain; charset=utf-8" {
		t.Fatalf("expected text/plain content type, got %q", contentType)
	}

	if disposition := recorder.Header().Get("Content-Disposition"); disposition == "" {
		t.Fatal("expected attachment content disposition")
	}

	if !containsAll(recorder.Body.String(), "MT5_HOST=0.0.0.0", "MT5_MODE=production") {
		t.Fatalf("unexpected env body: %s", recorder.Body)
	}
}

func TestCheckStatusHandlerSuccess(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{
		health: &mt5Model.BridgeHealth{Status: "ok", MT5Connected: true},
	}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodGet, bridgePath(uuid.New(), "/status"), "valid-token", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if !containsAll(recorder.Body.String(), `"status":"ok"`, `"mt5_connected":true`) {
		t.Fatalf("unexpected status body: %s", recorder.Body)
	}
}

func TestCheckBalanceHandlerSuccess(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{
		balance: &mt5Model.BridgeAccountInfo{Login: 414663150, Balance: 5000, Currency: "USD"},
	}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodGet, bridgePath(uuid.New(), "/balance"), "valid-token", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if !containsAll(recorder.Body.String(), `"login":414663150`, `"balance":5000`) {
		t.Fatalf("unexpected balance body: %s", recorder.Body)
	}
}

func TestDeleteBridgeHandlerSuccess(t *testing.T) {
	router := setupBridgeRouter(t, &fakeBridgeUseCase{}, authModel.RoleAdmin)

	recorder := performRequest(router, http.MethodDelete, bridgePath(uuid.New(), ""), "valid-token", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}

func containsAll(haystack string, needles ...string) bool {
	for _, needle := range needles {
		if !contains(haystack, needle) {
			return false
		}
	}

	return true
}

func contains(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}

	return -1
}

var _ = httptest.NewRecorder
