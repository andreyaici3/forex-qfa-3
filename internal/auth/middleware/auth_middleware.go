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
		authHeader := c.GetHeader("Authorization")
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			unauthorized(c)
			return
		}

		claims, err := m.tokenValidator.Validate(parts[1])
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

func GetUserIdentity(c *gin.Context) (UserIdentity, bool) {
	value, exists := c.Get(userIdentityKey)
	if !exists {
		return UserIdentity{}, false
	}

	identity, ok := value.(UserIdentity)
	return identity, ok
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"message": "unauthorized",
	})
}
