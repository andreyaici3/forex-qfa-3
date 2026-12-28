package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

var (
	ErrBridgeUnreachable = errors.New("bridge is unreachable")
	ErrBridgeAuthFailed  = errors.New("bridge rejected the api key")
	ErrBridgeBadResponse = errors.New("bridge returned an invalid response")
)

const (
	bridgeRequestTimeout = 10 * time.Second
	bridgeMaxBodyBytes   = 1 << 20
)

func (s *BridgeService) CheckStatus(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.BridgeHealth, error) {
	bridge, apiKey, err := s.bridgeConnection(ctx, accountID)
	if err != nil {
		return nil, err
	}

	var health model.BridgeHealth

	if err := s.callBridge(ctx, bridge, apiKey, "/health", &health); err != nil {
		return nil, err
	}

	return &health, nil
}

func (s *BridgeService) CheckBalance(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.BridgeAccountInfo, error) {
	bridge, apiKey, err := s.bridgeConnection(ctx, accountID)
	if err != nil {
		return nil, err
	}

	var info model.BridgeAccountInfo

	if err := s.callBridge(ctx, bridge, apiKey, "/account/info", &info); err != nil {
		return nil, err
	}

	return &info, nil
}

// bridgeConnection loads the bridge and its decrypted API key.
func (s *BridgeService) bridgeConnection(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.Bridge, string, error) {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return nil, "", err
	}

	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, "", fmt.Errorf("find bridge: %w", err)
	}

	if bridge == nil {
		return nil, "", ErrBridgeNotFound
	}

	apiKey, err := s.cipher.Decrypt(bridge.APIKeyEncrypted)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	return bridge, apiKey, nil
}

func (s *BridgeService) callBridge(
	ctx context.Context,
	bridge *model.Bridge,
	apiKey string,
	endpoint string,
	out any,
) error {
	ctx, cancel := context.WithTimeout(ctx, bridgeRequestTimeout)
	defer cancel()

	scheme := strings.ToLower(strings.TrimSpace(bridge.Scheme))
	if scheme != "https" {
		scheme = "http"
	}
	url := scheme + "://" + BridgeAddress(bridge) + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeUnreachable, err)
	}

	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeUnreachable, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, bridgeMaxBodyBytes))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeBadResponse, err)
	}

	switch {
	case resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden:
		return ErrBridgeAuthFailed
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return fmt.Errorf("%w: status %d: %s", ErrBridgeBadResponse, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeBadResponse, err)
	}

	return nil
}
