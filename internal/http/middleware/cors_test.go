package middleware

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newCORSTestRouter(cors CORS) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(
		RequestID(nil),
		cors.Normalize().Handler(slog.New(slog.NewTextHandler(&strings.Builder{}, nil))),
	)
	router.GET("/ping", func(ctx *gin.Context) {
		ctx.Status(http.StatusOK)
	})
	router.POST("/ping", func(ctx *gin.Context) {
		ctx.Status(http.StatusCreated)
	})

	return router
}

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	cors := DefaultCORS([]string{"http://localhost:3000"})
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("expected allowed origin header, got %q", got)
	}

	if got := recorder.Header().Get("Vary"); !strings.Contains(got, "Origin") {
		t.Fatalf("expected Vary: Origin, got %q", got)
	}
}

func TestCORSPreflightShortCircuits(t *testing.T) {
	cors := DefaultCORS([]string{"http://localhost:3000"})
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}

	if got := recorder.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "POST") {
		t.Fatalf("expected POST in allowed methods, got %q", got)
	}

	if got := recorder.Header().Get("Access-Control-Max-Age"); got != "43200" {
		t.Fatalf("expected 43200 max age, got %q", got)
	}
}

func TestCORSRejectsDisallowedOrigin(t *testing.T) {
	cors := DefaultCORS([]string{"http://localhost:3000"})
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://evil.example.com")
	router.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO header, got %q", got)
	}
}

func TestCORSPreflightDisallowedOriginHasNoAllowOrigin(t *testing.T) {
	cors := DefaultCORS([]string{"http://localhost:3000"})
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "http://evil.example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	router.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO header, got %q", got)
	}
}

func TestCORSDisabledWhenNoOrigins(t *testing.T) {
	cors := DefaultCORS(nil)
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	router.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no ACAO when disabled, got %q", got)
	}
}

func TestCORSWildcardOrigin(t *testing.T) {
	cors := DefaultCORS([]string{"*"})
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://any.example.com")
	router.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("expected wildcard, got %q", got)
	}
}

func TestCORSOriginMatchingIsCaseInsensitive(t *testing.T) {
	cors := DefaultCORS([]string{"http://LocalHost:3000"})
	router := newCORSTestRouter(cors)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	router.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://LocalHost:3000" {
		t.Fatalf("expected configured origin echoed, got %q", got)
	}
}
