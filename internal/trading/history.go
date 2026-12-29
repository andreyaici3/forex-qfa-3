package trading

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	mt5Model "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	mt5Service "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	"github.com/google/uuid"
)

type AccountSnapshot struct {
	Login          int64   `json:"login"`
	Server         string  `json:"server"`
	Company        string  `json:"company"`
	Currency       string  `json:"currency"`
	Leverage       int     `json:"leverage"`
	Balance        float64 `json:"balance"`
	Equity         float64 `json:"equity"`
	FloatingProfit float64 `json:"floating_profit"`
	Margin         float64 `json:"margin"`
	MarginFree     float64 `json:"margin_free"`
	TradeAllowed   bool    `json:"trade_allowed"`
	TradeExpert    bool    `json:"trade_expert"`
}

type GrowthSummary struct {
	AccountAvailable        bool    `json:"account_available"`
	RealizedProfit          float64 `json:"realized_profit"`
	OpenRunningProfit       float64 `json:"open_running_profit"`
	FloatingProfit          float64 `json:"floating_profit"`
	Balance                 float64 `json:"balance"`
	Equity                  float64 `json:"equity"`
	EstimatedInitialBalance float64 `json:"estimated_initial_balance"`
	GrowthAmount            float64 `json:"growth_amount"`
	GrowthPercent           float64 `json:"growth_percent"`
	EquityGrowthAmount      float64 `json:"equity_growth_amount"`
	EquityGrowthPercent     float64 `json:"equity_growth_percent"`
}

type HistoryResponse struct {
	Positions    []*HistoryItem   `json:"positions"`
	Summary      *HistorySummary  `json:"summary"`
	Account      *AccountSnapshot `json:"account"`
	AccountError string           `json:"account_error,omitempty"`
	Growth       GrowthSummary    `json:"growth"`
	CheckedAt    time.Time        `json:"checked_at"`
}

type SyncResult struct {
	SyncedPositions     int `json:"synced_positions"`
	ReconciledPositions int `json:"reconciled_positions"`
	UnmatchedPositions  int `json:"unmatched_positions"`
	mu                  sync.Mutex
}

func (r *SyncResult) addSynced() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.SyncedPositions++
	r.mu.Unlock()
}

func (r *SyncResult) addReconciled() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.ReconciledPositions++
	r.mu.Unlock()
}

func (r *SyncResult) addUnmatched() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.UnmatchedPositions++
	r.mu.Unlock()
}

type cachedBalance struct {
	info    *mt5Model.BridgeAccountInfo
	expires time.Time
}

func (s *Service) MemberHistory(ctx context.Context, userID, accountID uuid.UUID, limit, offset int) (*HistoryResponse, error) {
	if s.accounts != nil {
		account, err := s.accounts.FindByID(ctx, userID, accountID)
		if err != nil {
			return nil, fmt.Errorf("find account: %w", err)
		}
		if account == nil {
			return nil, mt5Service.ErrAccountNotFound
		}
	}
	return s.buildHistory(ctx, accountID, limit, offset, false)
}

func (s *Service) AdminHistory(ctx context.Context, accountID uuid.UUID, limit, offset int) (*HistoryResponse, error) {
	if s.accounts != nil {
		account, err := s.accounts.FindByIDAnyOwner(ctx, accountID)
		if err != nil {
			return nil, fmt.Errorf("find account: %w", err)
		}
		if account == nil {
			return nil, mt5Service.ErrAccountNotFound
		}
	}
	return s.buildHistory(ctx, accountID, limit, offset, false)
}

func (s *Service) buildHistory(ctx context.Context, accountID uuid.UUID, limit, offset int, freshBalance bool) (*HistoryResponse, error) {
	items, err := s.repo.ListHistoryByAccount(ctx, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	summary, err := s.repo.HistorySummary(ctx, accountID)
	if err != nil {
		return nil, err
	}

	resp := &HistoryResponse{
		Positions: items,
		Summary:   summary,
		CheckedAt: time.Now().UTC(),
		Growth: GrowthSummary{
			RealizedProfit:    summary.RealizedProfit,
			OpenRunningProfit: summary.OpenRunningProfit,
			GrowthAmount:      summary.RealizedProfit,
		},
	}

	info, accountErr := s.cachedAccountInfo(ctx, accountID, freshBalance)
	if accountErr != nil {
		resp.AccountError = accountErr.Error()
		return resp, nil
	}
	resp.Account = accountSnapshot(info)
	applyGrowth(&resp.Growth, info, summary.RealizedProfit)
	return resp, nil
}

func accountSnapshot(info *mt5Model.BridgeAccountInfo) *AccountSnapshot {
	if info == nil {
		return nil
	}
	return &AccountSnapshot{
		Login:          info.Login,
		Server:         info.Server,
		Company:        info.Company,
		Currency:       info.Currency,
		Leverage:       info.Leverage,
		Balance:        info.Balance,
		Equity:         info.Equity,
		FloatingProfit: info.Profit,
		Margin:         info.Margin,
		MarginFree:     info.MarginFree,
		TradeAllowed:   info.TradeAllowed,
		TradeExpert:    info.TradeExpert,
	}
}

func applyGrowth(g *GrowthSummary, info *mt5Model.BridgeAccountInfo, realized float64) {
	if g == nil || info == nil {
		return
	}
	g.AccountAvailable = true
	g.Balance = info.Balance
	g.Equity = info.Equity
	g.FloatingProfit = info.Profit
	g.RealizedProfit = realized
	g.GrowthAmount = realized
	g.EstimatedInitialBalance = info.Balance - realized
	if g.EstimatedInitialBalance > 0 {
		g.GrowthPercent = realized / g.EstimatedInitialBalance * 100
		g.EquityGrowthAmount = info.Equity - g.EstimatedInitialBalance
		g.EquityGrowthPercent = g.EquityGrowthAmount / g.EstimatedInitialBalance * 100
	}
}

// ReconcileAccount syncs active executions and fills realized P&L for closed
// executions that do not have profit data yet.
func (s *Service) cachedAccountInfo(ctx context.Context, accountID uuid.UUID, fresh bool) (*mt5Model.BridgeAccountInfo, error) {
	now := time.Now()
	s.balanceMu.Lock()
	cached, ok := s.balanceCache[accountID]
	s.balanceMu.Unlock()
	if !fresh && ok && now.Before(cached.expires) && cached.info != nil {
		return cached.info, nil
	}
	info, err := s.bridges.CheckBalance(ctx, accountID)
	if err != nil {
		return nil, err
	}
	s.balanceMu.Lock()
	s.balanceCache[accountID] = cachedBalance{info: info, expires: time.Now().Add(30 * time.Second)}
	s.balanceMu.Unlock()
	return info, nil
}

// StreamMemberHistory refreshes active executions from the bridge and builds
// a fresh account snapshot for the realtime positions stream.
func (s *Service) StreamMemberHistory(ctx context.Context, accountID uuid.UUID, limit, offset int) (*HistoryResponse, error) {
	active, err := s.repo.ListActiveByAccount(ctx, accountID)
	if err == nil && len(active) > 0 {
		// Only state transitions (pending -> open / closed) are persisted.
		res := &SyncResult{}
		s.processPending(ctx, active, res)
	}
	resp, err := s.buildHistory(ctx, accountID, limit, offset, true)
	if err != nil {
		return nil, err
	}
	s.overlayLivePositions(ctx, accountID, resp)
	return resp, nil
}

// overlayLivePositions reads open positions from the bridge and injects live
// running profit into the response without writing it to the database.
func (s *Service) overlayLivePositions(ctx context.Context, accountID uuid.UUID, resp *HistoryResponse) {
	if resp == nil || len(resp.Positions) == 0 {
		return
	}
	ticketSet := make(map[int64]struct{})
	tickets := make([]int64, 0)
	for _, p := range resp.Positions {
		if p == nil || p.Status != "open" {
			continue
		}
		t := int64(0)
		if p.PositionTicket != nil && *p.PositionTicket > 0 {
			t = *p.PositionTicket
		} else if p.Ticket != nil {
			t = *p.Ticket
		}
		if t <= 0 {
			continue
		}
		if _, seen := ticketSet[t]; !seen {
			ticketSet[t] = struct{}{}
			tickets = append(tickets, t)
		}
	}
	if len(tickets) == 0 {
		return
	}
	byTicket := make(map[int64]*mt5Service.TradePositionStatus, len(tickets))
	for i := 0; i < len(tickets); i += 100 {
		end := i + 100
		if end > len(tickets) {
			end = len(tickets)
		}
		statuses, err := s.bridges.TradePositionStatuses(ctx, accountID, tickets[i:end])
		if err != nil {
			continue
		}
		for j := range statuses {
			st := statuses[j]
			if st.Ticket > 0 {
				byTicket[st.Ticket] = &st
			}
		}
	}

	totalRunning := 0.0
	for _, p := range resp.Positions {
		if p == nil || p.Status != "open" {
			continue
		}
		t := int64(0)
		if p.PositionTicket != nil && *p.PositionTicket > 0 {
			t = *p.PositionTicket
		} else if p.Ticket != nil {
			t = *p.Ticket
		}
		ps := byTicket[t]
		if ps == nil {
			p.RunningProfit = nil
			continue
		}
		switch strings.ToLower(ps.Status) {
		case "open":
			running := ps.RunningProfit
			if running == 0 && ps.Profit != 0 {
				running = ps.Profit
			}
			val := running
			p.RunningProfit = &val
			totalRunning += running
			if p.OpenPrice == nil {
				if openPrice := optionalFloat(ps.PriceOpen); openPrice != nil {
					p.OpenPrice = openPrice
					_ = s.repo.EnsureOpenInfo(ctx, p.ID, openPrice)
				}
			}
		case "closed":
			openPrice := optionalFloat(ps.PriceOpen)
			closePrice := optionalFloat(ps.PriceClose)
			profit := ps.Profit
			net := ps.NetProfit
			reason := reasonFromProfit(net, ps.Comment)
			if err := s.repo.UpdateClosedSnapshot(ctx, p.ID, reason, openPrice, closePrice, &profit, &net, time.Now()); err == nil {
				p.Status = "closed"
				p.RunningProfit = nil
				p.OpenPrice = firstNonNil(openPrice, p.OpenPrice)
				p.ClosePrice = closePrice
				p.Profit = &profit
				p.NetProfit = &net
				now := time.Now().UTC()
				p.ClosedAt = &now
				p.CloseReason = &reason
			}
		default:
			p.RunningProfit = nil
		}
	}
	if resp.Summary != nil {
		resp.Summary.OpenRunningProfit = totalRunning
	}
	resp.Growth.OpenRunningProfit = totalRunning
}

func firstNonNil(a, b *float64) *float64 {
	if a != nil {
		return a
	}
	return b
}

func (s *Service) ReconcileAccount(ctx context.Context, accountID uuid.UUID) (*SyncResult, error) {
	res := &SyncResult{}
	active, err := s.repo.ListActiveByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	s.processPending(ctx, active, res)
	s.syncPositionGroups(ctx, filterPositionExecs(active), false, res)

	missing, err := s.repo.ListClosedMissingProfit(ctx, accountID)
	if err != nil {
		return nil, err
	}
	s.syncPositionGroups(ctx, missing, true, res)
	return res, nil
}
