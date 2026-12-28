package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/gin-gonic/gin"
)

// APIKey validates a static API key sent in the given header. It is kept as a
// reusable middleware for future external ingestion endpoints.
func APIKey(headerName string, expected string) gin.HandlerFunc {
	expected = strings.TrimSpace(expected)

	return func(c *gin.Context) {
		if expected == "" {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, response.Envelope{
				Status:  response.StatusError,
				Message: "api key is not configured",
			})
			return
		}

		provided := strings.TrimSpace(c.GetHeader(headerName))
		if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Envelope{
				Status:  response.StatusError,
				Message: "invalid api key",
			})
			return
		}

		c.Next()
	}
}
