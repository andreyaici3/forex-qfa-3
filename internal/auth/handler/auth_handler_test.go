package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/service"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type mockAuthUseCase struct {
	registerUser *model.User
	registerErr  error
	loginUser    *model.User
	loginErr     error
	getUser      *model.User
	getUserErr   error

	registerInput service.RegisterInput
	loginInput    service.LoginInput
	requestedID   uuid.UUID
}

func (m *mockAuthUseCase) Register(
	_ context.Context,
	input service.RegisterInput,
) (*model.User, error) {
	m.registerInput = input
	return m.registerUser, m.registerErr
}

func (m *mockAuthUseCase) Login(
	_ context.Context,
	input service.LoginInput,
) (*model.User, error) {
	m.loginInput = input
	return m.loginUser, m.loginErr
}

func (m *mockAuthUseCase) GetUser(
	_ context.Context,
	id uuid.UUID,
) (*model.User, error) {
	m.requestedID = id
	return m.getUser, m.getUserErr
}

type mockTokenValidator struct {
	claims *token.Claims
}

func (m *mockTokenValidator) Validate(_ string) (*token.Claims, error) {
	return m.claims, nil
}

type mockTokenGenerator struct {
	token string
	err   error
}

func (m *mockTokenGenerator) Generate(_ *model.User) (string, error) {
	return m.token, m.err
}

type responseEnvelope struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func setupAuthHandler(
	authService AuthUseCase,
	tokenGenerator TokenGenerator,
) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	handler := NewAuthHandler(
		authService,
		tokenGenerator,
		15*time.Minute,
	)

	router.POST("/register", handler.Register)
	router.POST("/login", handler.Login)

	return router
}

func decodeEnvelope(t *testing.T, recorder *httptest.ResponseRecorder) responseEnvelope {
	t.Helper()

	var envelope responseEnvelope

	err := json.Unmarshal(recorder.Body.Bytes(), &envelope)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	return envelope
}

func TestAuthHandler_Register(t *testing.T) {
	user := &model.User{
		ID:    uuid.New(),
		Name:  "Andrey",
		Email: "andrey@example.com",
		Role:  model.RoleMember,
	}

	tests := []struct {
		name           string
		body           string
		user           *model.User
		serviceErr     error
		token          string
		tokenErr       error
		expectedStatus int
		expectedResult string
		expectedMsg    string
	}{
		{
			name:           "success",
			body:           `{"name":"Andrey","email":"andrey@example.com","password":"StrongPassword123"}`,
			user:           user,
			token:          "access-token",
			expectedStatus: http.StatusCreated,
			expectedResult: "success",
			expectedMsg:    "Registration successful",
		},
		{
			name:           "invalid request body",
			body:           `{"name":`,
			expectedStatus: http.StatusBadRequest,
			expectedResult: "error",
			expectedMsg:    "invalid request body",
		},
		{
			name:           "missing required field",
			body:           `{"name":"Andrey","email":"andrey@example.com"}`,
			expectedStatus: http.StatusBadRequest,
			expectedResult: "error",
			expectedMsg:    "invalid request body",
		},
		{
			name:           "email already exists",
			body:           `{"name":"Andrey","email":"andrey@example.com","password":"StrongPassword123"}`,
			serviceErr:     service.ErrEmailAlreadyExists,
			expectedStatus: http.StatusConflict,
			expectedResult: "error",
			expectedMsg:    service.ErrEmailAlreadyExists.Error(),
		},
		{
			name:           "name too long",
			body:           `{"name":"Andrey","email":"andrey@example.com","password":"StrongPassword123"}`,
			serviceErr:     service.ErrNameTooLong,
			expectedStatus: http.StatusBadRequest,
			expectedResult: "error",
			expectedMsg:    service.ErrNameTooLong.Error(),
		},
		{
			name:           "internal service error",
			body:           `{"name":"Andrey","email":"andrey@example.com","password":"StrongPassword123"}`,
			serviceErr:     errors.New("database connection failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: "error",
			expectedMsg:    "failed to register user",
		},
		{
			name:           "token generation error",
			body:           `{"name":"Andrey","email":"andrey@example.com","password":"StrongPassword123"}`,
			user:           user,
			tokenErr:       errors.New("signing failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: "error",
			expectedMsg:    "failed to generate access token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authService := &mockAuthUseCase{
				registerUser: tt.user,
				registerErr:  tt.serviceErr,
			}

			tokenGenerator := &mockTokenGenerator{
				token: tt.token,
				err:   tt.tokenErr,
			}

			router := setupAuthHandler(authService, tokenGenerator)

			req := httptest.NewRequest(
				http.MethodPost,
				"/register",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d",
					tt.expectedStatus, recorder.Code)
			}

			envelope := decodeEnvelope(t, recorder)

			if envelope.Status != tt.expectedResult {
				t.Errorf("expected status envelope %q, got %q",
					tt.expectedResult, envelope.Status)
			}

			if envelope.Message != tt.expectedMsg {
				t.Errorf("expected message %q, got %q",
					tt.expectedMsg, envelope.Message)
			}

			if tt.expectedStatus == http.StatusCreated {
				var data AuthResponse

				if err := json.Unmarshal(envelope.Data, &data); err != nil {
					t.Fatalf("failed to decode auth data: %v", err)
				}

				if data.AccessToken != tt.token {
					t.Errorf("expected access token %q, got %q",
						tt.token, data.AccessToken)
				}

				if data.TokenType != "Bearer" {
					t.Errorf("expected token type Bearer, got %q",
						data.TokenType)
				}

				if data.ExpiresIn != 900 {
					t.Errorf("expected expires_in 900, got %d",
						data.ExpiresIn)
				}

				if data.User.Role != model.RoleMember {
					t.Errorf("expected member role, got %q",
						data.User.Role)
				}
			}
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	user := &model.User{
		ID:    uuid.New(),
		Name:  "Andrey",
		Email: "andrey@example.com",
		Role:  model.RoleMember,
	}

	tests := []struct {
		name           string
		body           string
		user           *model.User
		serviceErr     error
		token          string
		tokenErr       error
		expectedStatus int
		expectedResult string
		expectedMsg    string
	}{
		{
			name:           "success",
			body:           `{"email":"andrey@example.com","password":"StrongPassword123"}`,
			user:           user,
			token:          "access-token",
			expectedStatus: http.StatusOK,
			expectedResult: "success",
			expectedMsg:    "Login successful",
		},
		{
			name:           "invalid request body",
			body:           `{"email":`,
			expectedStatus: http.StatusBadRequest,
			expectedResult: "error",
			expectedMsg:    "invalid request body",
		},
		{
			name:           "missing required field",
			body:           `{"email":"andrey@example.com"}`,
			expectedStatus: http.StatusBadRequest,
			expectedResult: "error",
			expectedMsg:    "invalid request body",
		},
		{
			name:           "invalid credentials",
			body:           `{"email":"andrey@example.com","password":"wrong-password"}`,
			serviceErr:     service.ErrInvalidCredentials,
			expectedStatus: http.StatusUnauthorized,
			expectedResult: "error",
			expectedMsg:    "invalid email or password",
		},
		{
			name:           "internal service error",
			body:           `{"email":"andrey@example.com","password":"StrongPassword123"}`,
			serviceErr:     errors.New("database connection failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: "error",
			expectedMsg:    "failed to login",
		},
		{
			name:           "token generation error",
			body:           `{"email":"andrey@example.com","password":"StrongPassword123"}`,
			user:           user,
			tokenErr:       errors.New("signing failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: "error",
			expectedMsg:    "failed to generate access token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authService := &mockAuthUseCase{
				loginUser: tt.user,
				loginErr:  tt.serviceErr,
			}

			tokenGenerator := &mockTokenGenerator{
				token: tt.token,
				err:   tt.tokenErr,
			}

			router := setupAuthHandler(authService, tokenGenerator)

			req := httptest.NewRequest(
				http.MethodPost,
				"/login",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d",
					tt.expectedStatus, recorder.Code)
			}

			envelope := decodeEnvelope(t, recorder)

			if envelope.Status != tt.expectedResult {
				t.Errorf("expected status envelope %q, got %q",
					tt.expectedResult, envelope.Status)
			}

			if envelope.Message != tt.expectedMsg {
				t.Errorf("expected message %q, got %q",
					tt.expectedMsg, envelope.Message)
			}

			if tt.expectedStatus == http.StatusOK {
				var data AuthResponse

				if err := json.Unmarshal(envelope.Data, &data); err != nil {
					t.Fatalf("failed to decode auth data: %v", err)
				}

				if data.AccessToken != tt.token {
					t.Errorf("expected access token %q, got %q",
						tt.token, data.AccessToken)
				}

				if data.User.ID != user.ID {
					t.Errorf("expected user ID %s, got %s",
						user.ID, data.User.ID)
				}
			}
		})
	}
}

func setupMeRouter(authService AuthUseCase, userID uuid.UUID) *gin.Engine {
	gin.SetMode(gin.TestMode)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	middleware := authMiddleware.NewAuthMiddleware(&mockTokenValidator{
		claims: &token.Claims{
			Role: model.RoleMember,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject: userID.String(),
			},
		},
	}, logger)

	handler := NewAuthHandler(authService, &mockTokenGenerator{}, 15*time.Minute)

	router := gin.New()
	router.GET("/me", middleware.Authenticate(), handler.Me)
	return router
}

func TestAuthHandler_Me(t *testing.T) {
	userID := uuid.New()
	user := &model.User{
		ID:    userID,
		Name:  "Andrey",
		Email: "andrey@example.com",
		Role:  model.RoleMember,
	}

	tests := []struct {
		name           string
		user           *model.User
		serviceErr     error
		expectedStatus int
		expectedMsg    string
	}{
		{
			name:           "success",
			user:           user,
			expectedStatus: http.StatusOK,
			expectedMsg:    "User profile retrieved successfully",
		},
		{
			name:           "user not found",
			serviceErr:     service.ErrUserNotFound,
			expectedStatus: http.StatusNotFound,
			expectedMsg:    "user not found",
		},
		{
			name:           "internal service error",
			serviceErr:     errors.New("database connection failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedMsg:    "failed to get user profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authService := &mockAuthUseCase{
				getUser:    tt.user,
				getUserErr: tt.serviceErr,
			}

			router := setupMeRouter(authService, userID)

			req := httptest.NewRequest(http.MethodGet, "/me", nil)
			req.Header.Set("Authorization", "Bearer valid-token")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d",
					tt.expectedStatus, recorder.Code)
			}

			if authService.requestedID != userID {
				t.Errorf("expected user ID %s, got %s",
					userID, authService.requestedID)
			}

			envelope := decodeEnvelope(t, recorder)
			if envelope.Message != tt.expectedMsg {
				t.Errorf("expected message %q, got %q",
					tt.expectedMsg, envelope.Message)
			}

			if tt.expectedStatus == http.StatusOK {
				var data model.User
				if err := json.Unmarshal(envelope.Data, &data); err != nil {
					t.Fatalf("failed to decode user data: %v", err)
				}
				if data.Email != user.Email {
					t.Errorf("expected email %q, got %q", user.Email, data.Email)
				}
			}
		})
	}
}
