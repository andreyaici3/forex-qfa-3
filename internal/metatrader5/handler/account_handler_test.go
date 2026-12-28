package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	authToken "github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	mt5Model "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type staticValidator struct {
	userID uuid.UUID
}

func (v *staticValidator) Validate(tokenString string) (*authToken.Claims, error) {
	if tokenString != "valid-token" {
		return nil, errors.New("invalid token")
	}

	return &authToken.Claims{
		Role: model.RoleMember,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: v.userID.String(),
		},
	}, nil
}

type fakeAccountUseCase struct {
	account   *mt5Model.Account
	err       error
	lastInput service.CreateAccountInput
	lastUser  uuid.UUID
}

func (f *fakeAccountUseCase) Create(
	ctx context.Context,
	userID uuid.UUID,
	input service.CreateAccountInput,
) (*mt5Model.Account, error) {
	f.lastUser = userID
	f.lastInput = input

	return f.account, f.err
}

func (f *fakeAccountUseCase) List(
	ctx context.Context,
	userID uuid.UUID,
) ([]*mt5Model.Account, error) {
	return []*mt5Model.Account{f.account}, f.err
}

func (f *fakeAccountUseCase) Get(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*mt5Model.Account, error) {
	return f.account, f.err
}

func (f *fakeAccountUseCase) Update(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
	input service.UpdateAccountInput,
) (*mt5Model.Account, error) {
	return f.account, f.err
}

func (f *fakeAccountUseCase) ListAdmin(ctx context.Context) ([]*mt5Model.Account, error) {
	return []*mt5Model.Account{f.account}, f.err
}

func (f *fakeAccountUseCase) ExtendLicense(ctx context.Context, id uuid.UUID, months int) (*mt5Model.Account, error) {
	return f.account, f.err
}

func (f *fakeAccountUseCase) ExtendLicenseDays(ctx context.Context, id uuid.UUID, days int) (*mt5Model.Account, error) {
	return f.account, f.err
}

func (f *fakeAccountUseCase) SetLicenseExpiry(ctx context.Context, id uuid.UUID, expires time.Time) (*mt5Model.Account, error) {
	return f.account, f.err
}

func (f *fakeAccountUseCase) RevokeLicense(ctx context.Context, id uuid.UUID) (*mt5Model.Account, error) {
	return f.account, f.err
}

func (f *fakeAccountUseCase) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) error {
	return f.err
}

func setupAccountRouter(t *testing.T, useCase AccountUseCase) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()

	handler := NewAccountHandler(useCase)
	middleware := authMiddleware.NewAuthMiddleware(&staticValidator{
		userID: uuid.New(),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	accounts := router.Group("/api/v1/metatrader/accounts")
	accounts.Use(middleware.Authenticate())
	{
		accounts.POST("", handler.Create)
		accounts.GET("", handler.List)
		accounts.GET("/:id", handler.Get)
		accounts.PUT("/:id", handler.Update)
		accounts.DELETE("/:id", handler.Delete)
	}

	return router
}

func performRequest(
	router *gin.Engine,
	method string,
	path string,
	token string,
	body any,
) *httptest.ResponseRecorder {
	var payload bytes.Buffer

	if body != nil {
		_ = json.NewEncoder(&payload).Encode(body)
	}

	req := httptest.NewRequest(method, path, &payload)
	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	return recorder
}

func validPayload() map[string]any {
	return map[string]any{
		"name":         "My Demo Account",
		"login":        "12345678",
		"password":     "SuperSecretPassword!",
		"server":       "MetaQuotes-Demo",
		"broker":       "MetaQuotes",
		"account_type": "demo",
		"currency":     "IDR",
		"expires_at":   time.Now().Add(24 * time.Hour).Format(time.RFC3339),
	}
}

func TestCreateAccountSuccess(t *testing.T) {
	account := &mt5Model.Account{
		ID:          uuid.New(),
		Name:        "My Demo Account",
		Login:       "12345678",
		Server:      "MetaQuotes-Demo",
		Broker:      "MetaQuotes",
		AccountType: mt5Model.AccountTypeDemo,
		ExpiresAt:   nil,
	}

	useCase := &fakeAccountUseCase{account: account}
	router := setupAccountRouter(t, useCase)

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts",
		"valid-token",
		validPayload(),
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body)
	}

	if useCase.lastUser == uuid.Nil {
		t.Fatal("expected user ID from token to be forwarded")
	}

	if useCase.lastInput.Password != "SuperSecretPassword!" {
		t.Fatalf("expected password to be forwarded, got %q", useCase.lastInput.Password)
	}

	if useCase.lastInput.Currency != mt5Model.CurrencyIDR {
		t.Fatalf("expected currency IDR to be forwarded, got %q", useCase.lastInput.Currency)
	}

	var envelope response.Envelope
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if envelope.Status != response.StatusSuccess {
		t.Fatalf("expected success status, got %s", envelope.Status)
	}
}

func TestCreateAccountRequiresAuthentication(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{})

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts",
		"",
		validPayload(),
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}
}

func TestCreateAccountWithoutExpiry(t *testing.T) {
	account := &mt5Model.Account{
		ID:          uuid.New(),
		Name:        "My Demo Account",
		Login:       "12345678",
		Server:      "MetaQuotes-Demo",
		Broker:      "MetaQuotes",
		AccountType: mt5Model.AccountTypeDemo,
		ExpiresAt:   nil,
	}

	router := setupAccountRouter(t, &fakeAccountUseCase{account: account})

	payload := validPayload()
	delete(payload, "expires_at")

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts",
		"valid-token",
		payload,
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestCreateAccountRejectsInvalidBody(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{})

	payload := validPayload()
	delete(payload, "login")

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts",
		"valid-token",
		payload,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestCreateAccountDuplicate(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{
		err: service.ErrAccountAlreadyExists,
	})

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts",
		"valid-token",
		validPayload(),
	)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", recorder.Code)
	}
}

func TestCreateAccountInvalidCurrency(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{
		err: service.ErrCurrencyInvalid,
	})

	payload := validPayload()
	payload["currency"] = "EUR"

	recorder := performRequest(
		router,
		http.MethodPost,
		"/api/v1/metatrader/accounts",
		"valid-token",
		payload,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{
		err: service.ErrAccountNotFound,
	})

	recorder := performRequest(
		router,
		http.MethodGet,
		"/api/v1/metatrader/accounts/"+uuid.NewString(),
		"valid-token",
		nil,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}
}

func TestGetAccountInvalidID(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{})

	recorder := performRequest(
		router,
		http.MethodGet,
		"/api/v1/metatrader/accounts/not-a-uuid",
		"valid-token",
		nil,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestListAccountsSuccess(t *testing.T) {
	router := setupAccountRouter(t, &fakeAccountUseCase{
		account: &mt5Model.Account{ID: uuid.New()},
	})

	recorder := performRequest(
		router,
		http.MethodGet,
		"/api/v1/metatrader/accounts",
		"valid-token",
		nil,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}
