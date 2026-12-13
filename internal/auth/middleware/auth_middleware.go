package middleware

import (
	"net/http"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/andreyaici3/forex-qfa-3/internal/auth/token"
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
}

func NewAuthMiddleware(tokenValidator TokenValidator) *AuthMiddleware {
	return &AuthMiddleware{
		tokenValidator: tokenValidator,
	}
}

func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c)
			return
		}

		claims, err := m.tokenValidator.Validate(tokenString)
		if err != nil || claims == nil {
			unauthorized(c)
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			unauthorized(c)
			return
		}

		identity := UserIdentity{
			UserID: userID,
			Role:   claims.Role,
		}

		c.Set(userIdentityKey, identity)

		c.Next()
	}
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
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"message": "unauthorized",
	})
}

func forbidden(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"message": "forbidden",
	})
}
