package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const requestIDHeader = "X-Request-ID"

// RequestID attaches the application logger (if not already scoped), assigns
// (or reuses) a request ID, and echoes it back in the response header.
func RequestID(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}

	return func(c *gin.Context) {
		requestID := c.GetHeader(requestIDHeader)
		if requestID == "" {
			requestID = uuid.NewString()
		}

		ctx := logging.WithLogger(c.Request.Context(), logger)
		ctx = logging.WithRequestID(ctx, requestID)

		c.Request = c.Request.WithContext(ctx)
		c.Header(requestIDHeader, requestID)

		c.Next()
	}
}

// RequestLogger logs one line per request with the method, path, status,
// latency and request-scoped identifiers.
func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		fields := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"query", c.Request.URL.RawQuery,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
		}

		level := slog.LevelInfo
		switch {
		case c.Writer.Status() >= http.StatusInternalServerError:
			level = slog.LevelError
		case c.Writer.Status() >= http.StatusBadRequest:
			level = slog.LevelWarn
		}

		// The request-scoped logger already carries request_id and user_id.
		logging.FromContext(c.Request.Context()).Log(
			c.Request.Context(),
			level,
			"http request",
			fields...,
		)
	}
}

// Recovery recovers from panics, logs the stack trace through the structured
// logger, and returns a 500. It does not write anything to stderr itself.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			// A client that went away mid-response is not an application
			// fault: log it quietly and abort without a 500 body.
			if err, ok := recovered.(error); ok && isBrokenPipe(err) {
				logging.FromContext(c.Request.Context()).Debug(
					"client disconnected",
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"error", err,
				)

				c.Abort()
				return
			}

			logging.FromContext(c.Request.Context()).Error(
				"panic recovered",
				"panic", recovered,
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"stack", string(debug.Stack()),
			)

			if !c.Writer.Written() {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"status":  "error",
					"message": "internal server error",
					"data":    nil,
				})
			}
		}()

		c.Next()
	}
}

func isBrokenPipe(err error) bool {
	return errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, http.ErrAbortHandler)
}
