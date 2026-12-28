package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/token"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const userIdentityKey = "user_identity"

type TokenValidator interface {
	Validate(tokenString string) (*token.Claims, error)
}

type UserIdentity struct {
	UserID uuid.UUID
	Role   model.Role
}

type AuthMiddleware struct {
	tokenValidator TokenValidator
	logger         *slog.Logger
}

func NewAuthMiddleware(
	tokenValidator TokenValidator,
	logger *slog.Logger,
) *AuthMiddleware {
	if logger == nil {
		logger = slog.Default()
	}

	return &AuthMiddleware{
		tokenValidator: tokenValidator,
		logger:         logger,
	}
}

func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			m.reject(c, "missing or malformed authorization header")

			return
		}

		claims, err := m.tokenValidator.Validate(tokenString)
		if err != nil || claims == nil {
			m.reject(c, "invalid token", "error", err)

			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			m.reject(c, "invalid subject claim", "error", err)

			return
		}

		identity := UserIdentity{
			UserID: userID,
			Role:   claims.Role,
		}

		ctx := logging.WithUserID(c.Request.Context(), userID.String())
		c.Request = c.Request.WithContext(ctx)

		c.Set(userIdentityKey, identity)

		c.Next()
	}
}

// reject logs a denied authentication attempt and aborts with 401. The error
// detail is logged but never exposed to the client.
func (m *AuthMiddleware) reject(c *gin.Context, reason string, attrs ...any) {
	fields := []any{
		"reason", reason,
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"client_ip", c.ClientIP(),
	}

	fields = append(fields, attrs...)

	logging.FromContext(c.Request.Context()).Warn("authentication rejected", fields...)

	unauthorized(c)
}

// RequireRole aborts the request unless the authenticated user holds one of the
// given roles. It must be registered after Authenticate.
func (m *AuthMiddleware) RequireRole(roles ...model.Role) gin.HandlerFunc {
	allowed := make(map[model.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		identity, exists := GetUserIdentity(c)
		if !exists {
			unauthorized(c)
			return
		}

		if _, ok := allowed[identity.Role]; !ok {
			logging.FromContext(c.Request.Context()).Warn(
				"authorization rejected",
				"reason", "insufficient role",
				"role", identity.Role,
				"user_id", identity.UserID,
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
			)

			forbidden(c)
			return
		}

		c.Next()
	}
}

func GetUserIdentity(c *gin.Context) (UserIdentity, bool) {
	value, exists := c.Get(userIdentityKey)
	if !exists {
		return UserIdentity{}, false
	}

	identity, ok := value.(UserIdentity)
	return identity, ok
}

// bearerToken extracts the credentials from an Authorization header.
//
// It accepts both "Bearer <token>" and a bare "<token>". Swagger UI sends the
// raw value for apiKey security schemes without adding the "Bearer" prefix, so
// accepting both keeps the documented and manual clients working.
func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)

	switch len(parts) {
	case 1:
		return parts[0], true
	case 2:
		if !strings.EqualFold(parts[0], "Bearer") {
			return "", false
		}

		return parts[1], true
	default:
		return "", false
	}
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, response.Envelope{
		Status:  response.StatusError,
		Message: "unauthorized",
	})
}

func forbidden(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, response.Envelope{
		Status:  response.StatusError,
		Message: "forbidden",
	})
}
