package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS configures browser cross-origin access.
//
// AllowedOrigins holds exact origin (scheme + host + port, no trailing slash)
// entries. Empty means no cross-origin request is allowed, so the API is not
// accidentally reachable from any website. Preflight (OPTIONS) is answered
// here; the Access-Control-Allow-* headers are also attached to real
// responses. Authentication is bearer-token based, so credentials mode is not
// required.
type CORS struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
	MaxAgeSeconds  int
}

// DefaultCORS returns a CORS policy allowing only the given origins with the
// methods and headers used by this API.
func DefaultCORS(allowedOrigins []string) CORS {
	return CORS{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
			"Accept",
			"X-Request-ID",
		},
		MaxAgeSeconds: 12 * 60 * 60,
	}
}

// normalize fills in the methods, headers and preflight cache age when the
// caller only supplies allowed origins.
func (c CORS) Normalize() CORS {
	if c.AllowedMethods == nil {
		c.AllowedMethods = []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		}
	}

	if c.AllowedHeaders == nil {
		c.AllowedHeaders = []string{
			"Authorization",
			"Content-Type",
			"Accept",
			"X-Request-ID",
		}
	}

	if c.MaxAgeSeconds <= 0 {
		c.MaxAgeSeconds = 12 * 60 * 60
	}

	return c
}

func (c CORS) allowOrigin(origin string) (string, bool) {
	for _, allowed := range c.AllowedOrigins {
		if allowed == "*" {
			return "*", true
		}

		if strings.EqualFold(allowed, origin) {
			return allowed, true
		}
	}

	return "", false
}

// Handler returns middleware that applies the CORS policy.
func (c CORS) Handler(logger *slog.Logger) gin.HandlerFunc {
	if len(c.AllowedOrigins) == 0 {
		logger.Warn(
			"CORS disabled: no ALLOWED_ORIGINS configured, cross-origin requests will be rejected",
		)
	}

	// Headers are fixed per request; precompute them once.
	allowMethods := strings.Join(c.AllowedMethods, ", ")
	allowHeaders := strings.Join(c.AllowedHeaders, ", ")

	return func(ctx *gin.Context) {
		origin := ctx.Request.Header.Get("Origin")

		headers := ctx.Writer.Header()
		headers.Add("Vary", "Origin")

		if origin == "" {
			ctx.Next()
			return
		}

		allowOrigin, ok := c.allowOrigin(origin)
		if !ok {
			// No ACAO header: the browser blocks the response. Log once so
			// misconfiguration is visible without spamming every probe.
			logger.Warn(
				"CORS origin not allowed",
				"origin", origin,
				"method", ctx.Request.Method,
				"path", ctx.Request.URL.Path,
			)

			ctx.Next()
			return
		}

		headers.Set("Access-Control-Allow-Origin", allowOrigin)

		if allowOrigin == "*" {
			// With a wildcard we cannot echo credentials; this API uses
			// bearer tokens, so that is fine.
			headers.Del("Access-Control-Allow-Credentials")
		}

		if ctx.Request.Method == http.MethodOptions {
			headers.Set("Access-Control-Allow-Methods", allowMethods)
			headers.Set("Access-Control-Allow-Headers", allowHeaders)
			headers.Set("Access-Control-Max-Age", strconv.Itoa(c.MaxAgeSeconds))

			// End preflight early without hitting the handler chain.
			ctx.AbortWithStatus(http.StatusNoContent)

			return
		}

		headers.Set("Access-Control-Allow-Methods", allowMethods)
		headers.Set("Access-Control-Allow-Headers", allowHeaders)

		ctx.Next()
	}
}
