package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

const (
	bridgeConnCacheTTL  = 30 * time.Second
	symbolPointCacheTTL = 30 * time.Minute
)

type cachedBridgeConn struct {
	bridge  *model.Bridge
	apiKey  string
	expires time.Time
}

type cachedSymbolPoint struct {
	point   float64
	expires time.Time
}

func (s *BridgeService) cachedBridgeConnection(ctx context.Context, accountID uuid.UUID) (*model.Bridge, string, error) {
	now := time.Now()
	s.connMu.RLock()
	cached, ok := s.connCache[accountID]
	s.connMu.RUnlock()
	if ok && now.Before(cached.expires) && cached.bridge != nil && cached.apiKey != "" {
		return cached.bridge, cached.apiKey, nil
	}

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
	enrichBridge(bridge)

	s.connMu.Lock()
	s.connCache[accountID] = cachedBridgeConn{
		bridge:  bridge,
		apiKey:  apiKey,
		expires: now.Add(bridgeConnCacheTTL),
	}
	s.connMu.Unlock()
	return bridge, apiKey, nil
}

func (s *BridgeService) invalidateBridge(accountID uuid.UUID) {
	s.connMu.Lock()
	delete(s.connCache, accountID)
	s.connMu.Unlock()
}

func (s *BridgeService) getCachedSymbolPoint(accountID uuid.UUID, symbol string) (float64, bool) {
	key := accountID.String() + "|" + strings.ToUpper(strings.TrimSpace(symbol))
	s.pointMu.RLock()
	cached, ok := s.pointCache[key]
	s.pointMu.RUnlock()
	if !ok || time.Now().After(cached.expires) {
		return 0, false
	}
	return cached.point, true
}

func (s *BridgeService) setCachedSymbolPoint(accountID uuid.UUID, symbol string, point float64) {
	key := accountID.String() + "|" + strings.ToUpper(strings.TrimSpace(symbol))
	s.pointMu.Lock()
	s.pointCache[key] = cachedSymbolPoint{point: point, expires: time.Now().Add(symbolPointCacheTTL)}
	s.pointMu.Unlock()
}
