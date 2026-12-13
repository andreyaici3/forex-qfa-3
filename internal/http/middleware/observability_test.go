package middleware

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newBufferedLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	return logger, &buf
}

func TestRequestIDGeneratesAndEchoes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestID(nil))
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	router.ServeHTTP(recorder, req)

	requestID := recorder.Header().Get(requestIDHeader)
	if requestID == "" {
		t.Fatal("expected a generated request ID header")
	}

	if len(requestID) < 10 {
		t.Fatalf("expected UUID-like request ID, got %q", requestID)
	}
}

func TestRequestIDReusesIncoming(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestID(nil))
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set(requestIDHeader, "incoming-id")
	router.ServeHTTP(recorder, req)

	if got := recorder.Header().Get(requestIDHeader); got != "incoming-id" {
		t.Fatalf("expected incoming id to be reused, got %q", got)
	}
}

func TestRequestLoggerIncludesRequestIDAndStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logger, buf := newBufferedLogger()

	router := gin.New()
	router.Use(RequestID(logger), RequestLogger(logger))
	router.GET("/boom", func(c *gin.Context) {
		c.Status(http.StatusBadRequest)
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	router.ServeHTTP(recorder, req)

	output := buf.String()

	for _, want := range []string{
		"http request",
		"request_id",
		"status=400",
		"method=GET",
		"path=/boom",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("expected log to contain %q, got:\n%s", want, output)
		}
	}
}

func TestRecoveryLogsPanicAndReturns500(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logger, buf := newBufferedLogger()
	slog.SetDefault(logger)

	t.Cleanup(func() {
		slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	})

	router := gin.New()
	router.Use(RequestID(logger), Recovery())
	router.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}

	output := buf.String()

	if !strings.Contains(output, "panic recovered") {
		t.Fatalf("expected panic log, got:\n%s", output)
	}

	if !strings.Contains(output, "stack=") {
		t.Fatalf("expected stack trace in log, got:\n%s", output)
	}
}
