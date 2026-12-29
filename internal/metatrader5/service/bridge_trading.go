package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

type TradeOrderRequest struct {
	Symbol    string   `json:"symbol"`
	Type      string   `json:"type"`
	Volume    float64  `json:"volume"`
	Price     *float64 `json:"price,omitempty"`
	SL        *float64 `json:"sl,omitempty"`
	TP        *float64 `json:"tp,omitempty"`
	Deviation *int     `json:"deviation,omitempty"`
	Magic     *int64   `json:"magic,omitempty"`
	Comment   string   `json:"comment,omitempty"`
	DryRun    bool     `json:"dry_run"`
	AsyncMode bool     `json:"async_mode"`
}

type TradeOrderResult struct {
	Ticket         int64  `json:"ticket"`
	PositionTicket int64  `json:"position_ticket"`
	Status         string `json:"status"`
	Filled         bool   `json:"filled"`
	Raw            any    `json:"raw,omitempty"`
}

type ModifyTradeOrderRequest struct {
	Symbol string   `json:"symbol,omitempty"`
	Price  *float64 `json:"price,omitempty"`
	SL     *float64 `json:"sl,omitempty"`
	TP     *float64 `json:"tp,omitempty"`
}

type ModifyTradePositionRequest struct {
	SL *float64 `json:"sl,omitempty"`
	TP *float64 `json:"tp,omitempty"`
}

type CloseTradePositionRequest struct {
	Volume    *float64 `json:"volume,omitempty"`
	Deviation *int     `json:"deviation,omitempty"`
	Magic     *int64   `json:"magic,omitempty"`
	Comment   string   `json:"comment,omitempty"`
}

type TrailingRequest struct {
	Ticket     *int64   `json:"ticket,omitempty"`
	Symbol     *string  `json:"symbol,omitempty"`
	Magic      *int64   `json:"magic,omitempty"`
	Distance   *float64 `json:"distance,omitempty"`
	Step       *float64 `json:"step,omitempty"`
	Activation *float64 `json:"activation,omitempty"`
	Floor      *float64 `json:"floor,omitempty"`
	TrailMode  string   `json:"trail_mode,omitempty"`
	BETarget   *float64 `json:"be_target,omitempty"`
	BEOffset   *float64 `json:"be_offset,omitempty"`
	Mode       string   `json:"mode,omitempty"`
	Enabled    *bool    `json:"enabled,omitempty"`
}

func (s *BridgeService) bridgeTradeCall(
	ctx context.Context,
	accountID uuid.UUID,
	method string,
	endpoint string,
	payload any,
	out any,
) error {
	bridge, apiKey, err := s.bridgeConnection(ctx, accountID)
	if err != nil {
		return err
	}
	return bridgeHTTP(ctx, bridge, apiKey, method, endpoint, payload, out)
}

func bridgeHTTP(
	ctx context.Context,
	bridge *model.Bridge,
	apiKey string,
	method string,
	endpoint string,
	payload any,
	out any,
) error {
	ctx, cancel := context.WithTimeout(ctx, bridgeRequestTimeout)
	defer cancel()

	scheme := strings.ToLower(strings.TrimSpace(bridge.Scheme))
	if scheme != "https" {
		scheme = "http"
	}
	target := scheme + "://" + BridgeAddress(bridge) + endpoint

	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrBridgeBadResponse, err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeUnreachable, err)
	}
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := bridgeHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeUnreachable, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, bridgeMaxBodyBytes))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeBadResponse, err)
	}

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return ErrBridgeAuthFailed
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return fmt.Errorf("%w: status %d: %s", ErrBridgeBadResponse, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	if out == nil || len(bytes.TrimSpace(respBody)) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("%w: %v", ErrBridgeBadResponse, err)
	}
	return nil
}

func (s *BridgeService) PlaceTradeOrder(
	ctx context.Context,
	accountID uuid.UUID,
	req TradeOrderRequest,
) (*TradeOrderResult, error) {
	var raw any
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodPost, "/trading/orders", req, &raw); err != nil {
		return nil, err
	}
	res := &TradeOrderResult{Raw: raw}
	res.Ticket = findInt64(raw, "ticket", "order", "order_id", "order_ticket")
	res.PositionTicket = findInt64(raw, "position", "position_id", "position_ticket")
	res.Status = strings.ToLower(findString(raw, "status", "state", "result"))
	res.Filled = findBool(raw, "filled", "is_filled")
	if res.Ticket == 0 && res.PositionTicket == 0 {
		return nil, fmt.Errorf("%w: bridge response has no ticket", ErrBridgeBadResponse)
	}
	return res, nil
}

func (s *BridgeService) ModifyTradeOrder(ctx context.Context, accountID uuid.UUID, ticket int64, req ModifyTradeOrderRequest) error {
	return s.bridgeTradeCall(ctx, accountID, http.MethodPatch, fmt.Sprintf("/trading/orders/%d", ticket), req, nil)
}

func (s *BridgeService) CancelTradeOrder(ctx context.Context, accountID uuid.UUID, ticket int64) error {
	return s.bridgeTradeCall(ctx, accountID, http.MethodDelete, fmt.Sprintf("/trading/orders/%d", ticket), nil, nil)
}

func (s *BridgeService) ModifyTradePosition(ctx context.Context, accountID uuid.UUID, ticket int64, req ModifyTradePositionRequest) error {
	return s.bridgeTradeCall(ctx, accountID, http.MethodPatch, fmt.Sprintf("/trading/positions/%d", ticket), req, nil)
}

func (s *BridgeService) CloseTradePosition(ctx context.Context, accountID uuid.UUID, ticket int64, req CloseTradePositionRequest) error {
	return s.bridgeTradeCall(ctx, accountID, http.MethodPost, fmt.Sprintf("/trading/positions/%d/close", ticket), req, nil)
}

func (s *BridgeService) StartTrailing(ctx context.Context, accountID uuid.UUID, req TrailingRequest) error {
	return s.bridgeTradeCall(ctx, accountID, http.MethodPost, "/trading/trailing", req, nil)
}

func (s *BridgeService) StopTrailing(ctx context.Context, accountID uuid.UUID, ticket int64) error {
	return s.bridgeTradeCall(ctx, accountID, http.MethodDelete, fmt.Sprintf("/trading/trailing/%d", ticket), nil, nil)
}

type TradeOrderStatus struct {
	Ticket     int64   `json:"ticket"`
	Status     string  `json:"status"`
	PositionID int64   `json:"position_id,omitempty"`
	PriceOpen  float64 `json:"price_open,omitempty"`
	Reason     string  `json:"reason,omitempty"`
}

func (s *BridgeService) TradeOrderStatus(ctx context.Context, accountID uuid.UUID, ticket int64) (string, int64, error) {
	statuses, err := s.TradeOrderStatuses(ctx, accountID, []int64{ticket})
	if err != nil {
		return "", 0, err
	}
	for _, st := range statuses {
		if st.Ticket == ticket || len(statuses) == 1 {
			return st.Status, st.PositionID, nil
		}
	}
	return "not_found", 0, nil
}

func (s *BridgeService) TradeOrderStatuses(ctx context.Context, accountID uuid.UUID, tickets []int64) ([]TradeOrderStatus, error) {
	if len(tickets) == 0 {
		return []TradeOrderStatus{}, nil
	}
	var raw any
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodPost, "/account/orders/status", map[string]any{"tickets": tickets}, &raw); err != nil {
		return nil, err
	}
	items := resultItems(raw)
	out := make([]TradeOrderStatus, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, TradeOrderStatus{
			Ticket:     findInt64(m, "ticket", "order", "order_id"),
			Status:     strings.ToLower(findString(m, "status", "state", "state_name")),
			PositionID: findInt64(m, "position_id", "position", "position_ticket"),
			PriceOpen:  findFloat(m, "price_open", "open_price", "price"),
			Reason:     findString(m, "reason"),
		})
	}
	return out, nil
}

type TradePositionStatus struct {
	Ticket        int64   `json:"ticket"`
	Status        string  `json:"status"`
	Symbol        string  `json:"symbol,omitempty"`
	Type          string  `json:"type,omitempty"`
	Volume        float64 `json:"volume,omitempty"`
	PriceOpen     float64 `json:"price_open,omitempty"`
	PriceCurrent  float64 `json:"price_current,omitempty"`
	PriceClose    float64 `json:"price_close,omitempty"`
	SL            float64 `json:"sl,omitempty"`
	TP            float64 `json:"tp,omitempty"`
	Profit        float64 `json:"profit,omitempty"`
	Swap          float64 `json:"swap,omitempty"`
	Commission    float64 `json:"commission,omitempty"`
	Fee           float64 `json:"fee,omitempty"`
	RunningProfit float64 `json:"running_profit,omitempty"`
	NetProfit     float64 `json:"net_profit,omitempty"`
	Magic         int64   `json:"magic,omitempty"`
	Comment       string  `json:"comment,omitempty"`
	DealCount     int     `json:"deal_count,omitempty"`
}

type TradeDeal struct {
	Ticket      int64   `json:"ticket"`
	PositionID  int64   `json:"position_id,omitempty"`
	OrderTicket int64   `json:"order_ticket,omitempty"`
	Symbol      string  `json:"symbol"`
	Type        string  `json:"type"`
	Volume      float64 `json:"volume"`
	Price       float64 `json:"price"`
	Profit      float64 `json:"profit"`
	Comment     string  `json:"comment,omitempty"`
	Reason      string  `json:"reason,omitempty"`
}

func (s *BridgeService) TradePositionStatus(ctx context.Context, accountID uuid.UUID, ticket int64) (string, error) {
	status, err := s.TradePositionStatusDetail(ctx, accountID, ticket)
	if err != nil {
		return "", err
	}
	return status.Status, nil
}

func (s *BridgeService) TradePositionStatusDetail(ctx context.Context, accountID uuid.UUID, ticket int64) (*TradePositionStatus, error) {
	statuses, err := s.TradePositionStatuses(ctx, accountID, []int64{ticket})
	if err != nil {
		return nil, err
	}
	for i := range statuses {
		if statuses[i].Ticket == ticket {
			return &statuses[i], nil
		}
	}
	if len(statuses) == 1 {
		st := statuses[0]
		if st.Ticket == 0 {
			st.Ticket = ticket
		}
		return &st, nil
	}
	return &TradePositionStatus{Ticket: ticket, Status: "not_found"}, nil
}

func (s *BridgeService) TradePositionStatuses(ctx context.Context, accountID uuid.UUID, tickets []int64) ([]TradePositionStatus, error) {
	if len(tickets) == 0 {
		return []TradePositionStatus{}, nil
	}
	var raw any
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodPost, "/account/positions/status", map[string]any{"tickets": tickets}, &raw); err != nil {
		return nil, err
	}
	items := resultItems(raw)
	out := make([]TradePositionStatus, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, parsePositionStatus(m))
	}
	return out, nil
}

// TradeAccountPositions returns all currently open positions for the account.
// It is used as a fallback for matching pending executions whose position
// ticket differs from the original order ticket.
func (s *BridgeService) TradeAccountPositions(ctx context.Context, accountID uuid.UUID) ([]TradePositionStatus, error) {
	var raw any
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodGet, "/account/positions", nil, &raw); err != nil {
		return nil, err
	}
	items := resultItems(raw)
	out := make([]TradePositionStatus, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		st := parsePositionStatus(m)
		if st.Status == "" {
			st.Status = "open"
		}
		out = append(out, st)
	}
	return out, nil
}

func parsePositionStatus(m map[string]any) TradePositionStatus {
	st := TradePositionStatus{
		Ticket:        findInt64(m, "ticket", "position", "position_id"),
		Status:        strings.ToLower(findString(m, "status", "state")),
		Symbol:        findString(m, "symbol"),
		Type:          strings.ToUpper(findString(m, "type", "side")),
		Volume:        findFloat(m, "volume"),
		PriceOpen:     findFloat(m, "price_open", "open_price"),
		PriceCurrent:  findFloat(m, "price_current", "current_price"),
		PriceClose:    findFloat(m, "price_close", "close_price"),
		SL:            findFloat(m, "sl"),
		TP:            findFloat(m, "tp"),
		Profit:        findFloat(m, "profit"),
		Swap:          findFloat(m, "swap"),
		Commission:    findFloat(m, "commission"),
		Fee:           findFloat(m, "fee"),
		RunningProfit: findFloat(m, "running_profit"),
		Magic:         findInt64(m, "magic"),
		Comment:       findString(m, "comment"),
		DealCount:     int(findInt64(m, "deal_count")),
	}
	if net, ok := findFloatOK(m, "net_profit"); ok {
		st.NetProfit = net
	} else {
		st.NetProfit = st.Profit
	}
	return st
}

func (s *BridgeService) TradeHistoryDeals(ctx context.Context, accountID uuid.UUID) ([]TradeDeal, error) {
	var raw any
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodGet, "/account/history/deals", nil, &raw); err != nil {
		return nil, err
	}
	items := resultItems(raw)
	out := make([]TradeDeal, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, TradeDeal{
			Ticket:      findInt64(m, "ticket", "deal", "deal_id", "id"),
			PositionID:  findInt64(m, "position", "position_id", "position_ticket"),
			OrderTicket: findInt64(m, "order", "order_id", "order_ticket"),
			Symbol:      findString(m, "symbol"),
			Type:        strings.ToUpper(findString(m, "type", "side")),
			Volume:      findFloat(m, "volume"),
			Price:       findFloat(m, "price", "close_price", "price_close"),
			Profit:      findFloat(m, "profit"),
			Comment:     findString(m, "comment"),
			Reason:      strings.ToLower(findString(m, "reason", "close_reason", "state")),
		})
	}
	return out, nil
}

func resultItems(v any) []any {
	if arr, ok := v.([]any); ok {
		return arr
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	for _, key := range []string{"results", "items", "deals", "positions", "orders"} {
		if arr, ok := lookupDirect(m, key).([]any); ok {
			return arr
		}
	}
	if data, ok := lookupDirect(m, "data").(map[string]any); ok {
		for _, key := range []string{"results", "items", "deals", "positions", "orders", "data"} {
			if arr, ok := lookupDirect(data, key).([]any); ok {
				return arr
			}
		}
		if arr, ok := lookupDirect(data, "data").([]any); ok {
			return arr
		}
	}
	if arr, ok := lookupDirect(m, "data").([]any); ok {
		return arr
	}
	return nil
}

func lookupDirect(m map[string]any, key string) any {
	if val, ok := m[key]; ok {
		return val
	}
	for k, val := range m {
		if strings.EqualFold(k, key) {
			return val
		}
	}
	return nil
}

func (s *BridgeService) MarketPrice(ctx context.Context, accountID uuid.UUID, symbol string) (float64, error) {
	var raw any
	endpoint := "/market/ticks?symbol=" + url.QueryEscape(strings.TrimSpace(symbol))
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodGet, endpoint, nil, &raw); err != nil {
		return 0, err
	}
	if price, ok := findPrice(raw); ok && price > 0 {
		return price, nil
	}
	return 0, fmt.Errorf("%w: no market price in response", ErrBridgeBadResponse)
}

func (s *BridgeService) SymbolPoint(ctx context.Context, accountID uuid.UUID, symbol string) (float64, error) {
	symbol = strings.TrimSpace(symbol)
	if point, ok := s.getCachedSymbolPoint(accountID, symbol); ok {
		return point, nil
	}
	var raw any
	endpoint := "/market/symbols/" + url.PathEscape(symbol)
	if err := s.bridgeTradeCall(ctx, accountID, http.MethodGet, endpoint, nil, &raw); err != nil {
		return 0, err
	}
	if point := findFloat(raw, "point", "trade_tick_size", "tick_size"); point > 0 {
		s.setCachedSymbolPoint(accountID, symbol, point)
		return point, nil
	}
	if digits := findFloat(raw, "digits", "price_digits"); digits >= 0 && digits <= 10 {
		point := pow10(-int(digits))
		s.setCachedSymbolPoint(accountID, symbol, point)
		return point, nil
	}
	return 0, fmt.Errorf("%w: no point/digits in symbol info", ErrBridgeBadResponse)
}

func pow10(n int) float64 {
	v := 1.0
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}

func firstResult(v any) any {
	if m, ok := v.(map[string]any); ok {
		if results, ok := m["results"].([]any); ok && len(results) > 0 {
			return results[0]
		}
		if data, ok := m["data"].(map[string]any); ok {
			if results, ok := data["results"].([]any); ok && len(results) > 0 {
				return results[0]
			}
		}
	}
	return v
}

func findInt64(v any, keys ...string) int64 {
	if f, ok := findFloatOK(v, keys...); ok {
		return int64(f)
	}
	if s := findString(v, keys...); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n
		}
	}
	return 0
}

func findFloat(v any, keys ...string) float64 {
	f, _ := findFloatOK(v, keys...)
	return f
}

func findFloatOK(v any, keys ...string) (float64, bool) {
	for _, key := range keys {
		if val, ok := lookupKey(v, key); ok {
			switch n := val.(type) {
			case float64:
				return n, true
			case json.Number:
				f, err := n.Float64()
				return f, err == nil
			case int:
				return float64(n), true
			case int64:
				return float64(n), true
			case string:
				f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
				return f, err == nil
			}
		}
	}
	return 0, false
}

func findString(v any, keys ...string) string {
	for _, key := range keys {
		if val, ok := lookupKey(v, key); ok {
			switch s := val.(type) {
			case string:
				return strings.TrimSpace(s)
			case float64:
				if s == float64(int64(s)) {
					return strconv.FormatInt(int64(s), 10)
				}
				return strconv.FormatFloat(s, 'f', -1, 64)
			}
		}
	}
	return ""
}

func findBool(v any, keys ...string) bool {
	for _, key := range keys {
		if val, ok := lookupKey(v, key); ok {
			switch b := val.(type) {
			case bool:
				return b
			case string:
				return strings.EqualFold(b, "true")
			}
		}
	}
	return false
}

func lookupKey(v any, key string) (any, bool) {
	switch node := v.(type) {
	case map[string]any:
		for k, val := range node {
			if strings.EqualFold(k, key) {
				return val, true
			}
		}
		for _, val := range node {
			if found, ok := lookupKey(val, key); ok {
				return found, true
			}
		}
	case []any:
		for _, val := range node {
			if found, ok := lookupKey(val, key); ok {
				return found, true
			}
		}
	}
	return nil, false
}

func findPrice(v any) (float64, bool) {
	if f, ok := findFloatOK(v, "bid", "ask", "price", "last", "bid_price", "ask_price", "close"); ok {
		return f, true
	}
	return 0, false
}
