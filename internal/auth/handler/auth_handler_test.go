package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockAuthUseCase struct {
	registerUser *model.User
	registerErr  error
	loginUser    *model.User
	loginErr     error

	registerInput service.RegisterInput
	loginInput    service.LoginInput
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
