package middleware

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockTokenValidator struct {
	claims *token.Claims
	err    error
}

func (m *mockTokenValidator) Validate(tokenString string) (*token.Claims, error) {
	if tokenString != "valid-token" {
		return nil, errors.New("invalid token")
	}

	return m.claims, m.err
}

func setupRouter(validator TokenValidator) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	authMiddleware := NewAuthMiddleware(validator, testLogger())

	router.GET("/protected",
		authMiddleware.Authenticate(),
		func(c *gin.Context) {
			identity, exists := GetUserIdentity(c)
			if !exists {
				c.JSON(http.StatusInternalServerError, gin.H{
					"message": "identity not found",
				})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"user_id": identity.UserID.String(),
				"role":    identity.Role,
			})
		},
	)

	return router
}

func TestAuthMiddleware_Authenticate(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name           string
		authHeader     string
		claims         *token.Claims
		validatorError error
		expectedStatus int
		expectedUserID string
		expectedRole   model.Role
	}{
		{
			name:       "valid token",
			authHeader: "Bearer valid-token",
			claims: &token.Claims{
				RegisteredClaims: jwtRegisteredClaims(userID.String()),
				Role:             model.RoleMember,
			},
			expectedStatus: http.StatusOK,
			expectedUserID: userID.String(),
			expectedRole:   model.RoleMember,
		},
		{
			name:       "valid token with lowercase bearer scheme",
			authHeader: "bearer valid-token",
			claims: &token.Claims{
				RegisteredClaims: jwtRegisteredClaims(userID.String()),
				Role:             model.RoleMember,
			},
			expectedStatus: http.StatusOK,
			expectedUserID: userID.String(),
			expectedRole:   model.RoleMember,
		},
		{
			name:       "raw token without scheme as sent by swagger ui",
			authHeader: "valid-token",
			claims: &token.Claims{
				RegisteredClaims: jwtRegisteredClaims(userID.String()),
				Role:             model.RoleMember,
			},
			expectedStatus: http.StatusOK,
			expectedUserID: userID.String(),
			expectedRole:   model.RoleMember,
		},
		{
			name:           "missing authorization header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid authorization scheme",
			authHeader:     "Basic valid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "too many header parts",
			authHeader:     "Bearer valid-token extra",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "validator returns error",
			authHeader:     "Bearer valid-token",
			claims:         &token.Claims{},
			validatorError: errors.New("token expired"),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid user ID",
			authHeader: "Bearer valid-token",
			claims: &token.Claims{
				RegisteredClaims: jwtRegisteredClaims("invalid-uuid"),
				Role:             model.RoleMember,
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "missing claims",
			authHeader:     "Bearer valid-token",
			claims:         nil,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := &mockTokenValidator{
				claims: tt.claims,
				err:    tt.validatorError,
			}

			router := setupRouter(validator)

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			require.Equal(t, tt.expectedStatus, recorder.Code)

			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, recorder.Body.String(), tt.expectedUserID)
				assert.Contains(t, recorder.Body.String(), string(tt.expectedRole))
			}
		})
	}
}

func TestAuthMiddleware_RequireRole(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name           string
		role           model.Role
		expectedStatus int
	}{
		{name: "admin allowed", role: model.RoleAdmin, expectedStatus: http.StatusOK},
		{name: "member forbidden", role: model.RoleMember, expectedStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := &mockTokenValidator{
				claims: &token.Claims{
					RegisteredClaims: jwtRegisteredClaims(userID.String()),
					Role:             tt.role,
				},
			}

			gin.SetMode(gin.TestMode)

			router := gin.New()
			authMiddleware := NewAuthMiddleware(validator, testLogger())

			router.GET("/admin",
				authMiddleware.Authenticate(),
				authMiddleware.RequireRole(model.RoleAdmin),
				func(c *gin.Context) {
					c.Status(http.StatusOK)
				},
			)

			req := httptest.NewRequest(http.MethodGet, "/admin", nil)
			req.Header.Set("Authorization", "Bearer valid-token")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			require.Equal(t, tt.expectedStatus, recorder.Code)
		})
	}
}

func TestAuthMiddleware_RequireRoleWithoutIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	authMiddleware := NewAuthMiddleware(&mockTokenValidator{}, testLogger())

	router.GET("/admin",
		authMiddleware.RequireRole(model.RoleAdmin),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func jwtRegisteredClaims(subject string) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject: subject,
	}
}
