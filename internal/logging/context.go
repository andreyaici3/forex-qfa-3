package logging

import (
	"context"
	"log/slog"
)

type contextKey struct{}

type logContext struct {
	logger    *slog.Logger
	requestID string
	userID    string
}

func get(ctx context.Context) *logContext {
	if ctx == nil {
		return nil
	}

	value, ok := ctx.Value(contextKey{}).(*logContext)
	if !ok {
		return nil
	}

	return value
}

// WithLogger stores logger in ctx, preserving any request ID and user ID
// already attached to the context.
func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	current := get(ctx)
	next := &logContext{logger: logger}

	if current != nil {
		next.requestID = current.requestID
		next.userID = current.userID
	}

	return context.WithValue(ctx, contextKey{}, next)
}

// WithContext is kept as an alias for WithLogger for readability at call sites
// where the intent is "attach the logger for this context".
func WithContext(ctx context.Context, logger *slog.Logger) context.Context {
	return WithLogger(ctx, logger)
}

// FromContext returns the request-scoped logger, or the default logger when
// none has been attached.
func FromContext(ctx context.Context) *slog.Logger {
	if current := get(ctx); current != nil && current.logger != nil {
		return current.logger
	}

	return slog.Default()
}

// WithRequestID attaches a request ID to ctx and to the request-scoped logger.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	current := get(ctx)
	next := &logContext{requestID: requestID}

	if current != nil {
		next.logger = current.logger
		next.userID = current.userID
	}

	if next.logger == nil {
		next.logger = slog.Default()
	}

	next.logger = next.logger.With("request_id", requestID)

	return context.WithValue(ctx, contextKey{}, next)
}

func RequestIDFromContext(ctx context.Context) string {
	if current := get(ctx); current != nil {
		return current.requestID
	}

	return ""
}

// WithUserID attaches the authenticated user to ctx and to the request-scoped
// logger so that every later log line can be traced back to a user.
func WithUserID(ctx context.Context, userID string) context.Context {
	current := get(ctx)
	next := &logContext{userID: userID}

	if current != nil {
		next.logger = current.logger
		next.requestID = current.requestID
	}

	if next.logger == nil {
		next.logger = slog.Default()
	}

	next.logger = next.logger.With("user_id", userID)

	return context.WithValue(ctx, contextKey{}, next)
}

func UserIDFromContext(ctx context.Context) string {
	if current := get(ctx); current != nil {
		return current.userID
	}

	return ""
}
