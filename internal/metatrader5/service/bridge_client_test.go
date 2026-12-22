package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

// newBridgeServer starts a fake bridge and returns the service pointed at it.
// The host stored in the bridge is the test server's host:port split up.
func newBridgeServer(
	t *testing.T,
	apiKey string,
	handler http.HandlerFunc,
) (*BridgeService, uuid.UUID) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}

	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatalf("parse server port: %v", err)
	}

	accountID := uuid.New()

	repo := newMockBridgeRepository()
	repo.bridges[accountID] = bridgeForTest(accountID, parsed.Hostname(), port, apiKey)

	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	return svc, accountID
}

// bridgeForTest stores the API key already encrypted the way
// roundTripCipher decrypts it ("enc:<plain>").
func bridgeForTest(accountID uuid.UUID, host string, port int, apiKey string) *model.Bridge {
	return &model.Bridge{
		ID:              uuid.New(),
		AccountID:       accountID,
		Host:            host,
		Port:            port,
		APIKeyEncrypted: "enc:" + apiKey,
	}
}

func TestCheckStatusSuccess(t *testing.T) {
	svc, accountID := newBridgeServer(t, "secret-key", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("expected /health, got %s", r.URL.Path)
		}

		if r.Header.Get("X-API-Key") != "secret-key" {
			t.Errorf("expected api key header, got %q", r.Header.Get("X-API-Key"))
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":            "ok",
			"mt5_connected":     true,
			"account_available": true,
			"account":           map[string]any{"login": 414663150, "balance": 5000},
			"identity":          map[string]any{"app": "MT5 Bridge", "port": 8020},
			"supervisor":        map[string]any{"state": "connected"},
		})
	})

	health, err := svc.CheckStatus(context.Background(), accountID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if health.Status != "ok" || !health.MT5Connected {
		t.Fatalf("unexpected health: %+v", health)
	}

	if health.Account == nil || health.Account.Balance != 5000 {
		t.Fatalf("expected account balance 5000, got %+v", health.Account)
	}
}

func TestCheckBalanceSuccess(t *testing.T) {
	svc, accountID := newBridgeServer(t, "secret-key", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/info" {
			t.Errorf("expected /account/info, got %s", r.URL.Path)
		}

		if r.Header.Get("X-API-Key") != "secret-key" {
			t.Errorf("expected api key header, got %q", r.Header.Get("X-API-Key"))
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"login":    414663150,
			"currency": "USD",
			"balance":  5000,
			"equity":   5000,
		})
	})

	info, err := svc.CheckBalance(context.Background(), accountID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if info.Login != 414663150 || info.Balance != 5000 || info.Currency != "USD" {
		t.Fatalf("unexpected account info: %+v", info)
	}
}

func TestCheckStatusUnauthorized(t *testing.T) {
	svc, accountID := newBridgeServer(t, "wrong-key", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, err := svc.CheckStatus(context.Background(), accountID)
	if !errors.Is(err, ErrBridgeAuthFailed) {
		t.Fatalf("expected ErrBridgeAuthFailed, got %v", err)
	}
}

func TestCheckBalanceServerError(t *testing.T) {
	svc, accountID := newBridgeServer(t, "secret-key", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	_, err := svc.CheckBalance(context.Background(), accountID)
	if !errors.Is(err, ErrBridgeBadResponse) {
		t.Fatalf("expected ErrBridgeBadResponse, got %v", err)
	}
}

func TestCheckBalanceInvalidJSON(t *testing.T) {
	svc, accountID := newBridgeServer(t, "secret-key", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	})

	_, err := svc.CheckBalance(context.Background(), accountID)
	if !errors.Is(err, ErrBridgeBadResponse) {
		t.Fatalf("expected ErrBridgeBadResponse, got %v", err)
	}
}

func TestCheckStatusUnreachable(t *testing.T) {
	accountID := uuid.New()

	repo := newMockBridgeRepository()
	// Port 1 is not listening, so the dial fails.
	repo.bridges[accountID] = bridgeForTest(accountID, "127.0.0.1", 1, "secret-key")

	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, err := svc.CheckStatus(context.Background(), accountID)
	if !errors.Is(err, ErrBridgeUnreachable) {
		t.Fatalf("expected ErrBridgeUnreachable, got %v", err)
	}
}

func TestCheckStatusBridgeNotFound(t *testing.T) {
	accountID := uuid.New()
	svc := newTestBridgeService(
		newMockBridgeRepository(),
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, err := svc.CheckStatus(context.Background(), accountID)
	if !errors.Is(err, ErrBridgeNotFound) {
		t.Fatalf("expected ErrBridgeNotFound, got %v", err)
	}
}
