package trading

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mt5Model "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	mt5Repo "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/repository"
	mt5Service "github.com/andreyaici3/forex-qfa-3/internal/metatrader5/service"
	signalModel "github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/google/uuid"
)

type Service struct {
	repo       *Repository
	bridges    *mt5Service.BridgeService
	strategies mt5Repo.StrategyRepository
	accounts   mt5Repo.AccountRepository
	logger     *slog.Logger

	jobs  chan func(context.Context)
	locks sync.Map

	activeSyncs  atomic.Int64
	processedOps atomic.Int64
	failedOps    atomic.Int64
	statsMu      sync.Mutex
	lastSyncAt   time.Time
	lastSyncDur  time.Duration
	lastSynced   int
	lastFailed   int
	lastSyncErr  string

	balanceMu    sync.Mutex
	balanceCache map[uuid.UUID]cachedBalance
}

func NewService(
	repo *Repository,
	bridges *mt5Service.BridgeService,
	strategies mt5Repo.StrategyRepository,
	accounts mt5Repo.AccountRepository,
	logger *slog.Logger,
) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:         repo,
		bridges:      bridges,
		strategies:   strategies,
		accounts:     accounts,
		logger:       logger,
		jobs:         make(chan func(context.Context), 2048),
		balanceCache: make(map[uuid.UUID]cachedBalance),
	}
}

func cloneSignal(sig *signalModel.Signal) *signalModel.Signal {
	if sig == nil {
		return nil
	}
	cp := *sig
	if sig.TakeProfitTargets != nil {
		cp.TakeProfitTargets = append([]float64(nil), sig.TakeProfitTargets...)
	}
	if sig.RawPayload != nil {
		cp.RawPayload = append([]byte(nil), sig.RawPayload...)
	}
	return &cp
}

func (s *Service) enqueue(ctx context.Context, job func(context.Context)) {
	if s == nil || job == nil {
		return
	}
	select {
	case s.jobs <- job:
	default:
		select {
		case s.jobs <- job:
		case <-ctx.Done():
			s.logger.Warn("execution queue full, job skipped")
		}
	}
}

// RunWorkers runs the async signal execution pool with bounded concurrency.
func (s *Service) RunWorkers(ctx context.Context) {
	const workers = 8
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job := <-s.jobs:
					if job != nil {
						job(ctx)
					}
				}
			}
		}()
	}
	wg.Wait()
}

func (s *Service) OnSignalEntry(ctx context.Context, sig *signalModel.Signal, previous *signalModel.Signal, action string) error {
	if s == nil || sig == nil {
		return nil
	}
	eligible, err := s.strategies.FindEligibleBySymbol(ctx, sig.Symbol)
	if err != nil {
		return fmt.Errorf("load eligible strategies: %w", err)
	}
	for _, strategy := range eligible {
		st := *strategy
		sigCopy := cloneSignal(sig)
		prevCopy := cloneSignal(previous)
		s.enqueue(ctx, func(jobCtx context.Context) {
			s.processStrategyJob(jobCtx, &st, sigCopy, prevCopy, action)
		})
	}
	return nil
}

func (s *Service) processStrategyJob(
	ctx context.Context,
	strategy *mt5Model.Strategy,
	sig *signalModel.Signal,
	previous *signalModel.Signal,
	action string,
) {
	if strategy == nil || sig == nil {
		return
	}
	lockKey := strategy.AccountID.String() + "|" + strings.ToLower(sig.Symbol)
	lock, _ := s.locks.LoadOrStore(lockKey, &sync.Mutex{})
	mu := lock.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()

	if previous != nil && strategy.OppositeClose && previous.Direction != sig.Direction {
		s.closeAccountSymbolExecutions(ctx, strategy.AccountID, sig.Symbol, "opposite")
	}
	if !directionAllowed(strategy.Direction, sig.Direction) {
		return
	}
	if err := s.executeForStrategy(ctx, strategy, sig, action); err != nil {
		s.failedOps.Add(1)
		s.logger.Warn("strategy execution failed", "strategy_id", strategy.ID, "account_id", strategy.AccountID, "signal_id", sig.ID, "error", err)
		return
	}
	s.processedOps.Add(1)
}

func (s *Service) OnSignalTPHit(ctx context.Context, sig *signalModel.Signal, hit *signalModel.SignalTPHit) error {
	if s == nil || sig == nil || hit == nil {
		return nil
	}
	if sig.Status == signalModel.StatusClosed && sig.CloseReason != nil && *sig.CloseReason == "full_tp" {
		signalID := sig.ID
		s.enqueue(ctx, func(jobCtx context.Context) {
			execs, err := s.repo.ListActiveBySignal(jobCtx, signalID)
			if err != nil {
				s.logger.Warn("full_tp load active executions failed", "signal_id", signalID, "error", err)
				return
			}
			for _, e := range execs {
				lockKey := e.AccountID.String() + "|" + strings.ToLower(e.Symbol)
				lock, _ := s.locks.LoadOrStore(lockKey, &sync.Mutex{})
				mu := lock.(*sync.Mutex)
				mu.Lock()
				s.closeExecutions(jobCtx, []*Execution{e}, "full_tp")
				mu.Unlock()
			}
		})
	}
	return nil
}

func directionAllowed(strategyDirection mt5Model.Direction, signalDirection signalModel.Direction) bool {
	if strategyDirection == "" || strategyDirection == mt5Model.DirectionBoth {
		return true
	}
	if signalDirection == signalModel.DirectionBuy {
		return strategyDirection == mt5Model.DirectionLong
	}
	return strategyDirection == mt5Model.DirectionShort
}

func (s *Service) executeForStrategy(ctx context.Context, strategy *mt5Model.Strategy, sig *signalModel.Signal, action string) error {
	existing, err := s.repo.FindBySignalAccount(ctx, sig.ID, strategy.AccountID)
	if err != nil {
		return err
	}
	if existing != nil && existing.Status == "failed" && action == "entry_updated" {
		return nil
	}

	bridge, err := s.bridges.Get(ctx, strategy.AccountID)
	if err != nil {
		return err
	}
	req, basePrice, err := s.buildOrderRequest(ctx, strategy, bridge, sig)
	requestRaw, _ := json.Marshal(req)
	if err != nil {
		if existing != nil {
			msg := err.Error()
			_ = s.repo.UpdateError(ctx, existing.ID, &msg)
			return err
		}
		exec := &Execution{
			SignalID: sig.ID, AccountID: strategy.AccountID, StrategyID: &strategy.ID,
			Symbol: sig.Symbol, BrokerSymbol: strategy.BrokerSymbol,
			Direction: string(sig.Direction), EntryMode: string(strategy.EntryMode),
			OrderType: orderTypeFor(sig.Direction, strategy.EntryMode), Volume: strategy.Lot,
			Status: "failed", LastError: strPtr(err.Error()), RequestPayload: requestRaw,
		}
		_ = s.repo.Insert(ctx, exec)
		return err
	}

	if existing != nil {
		return s.modifyExisting(ctx, existing, strategy, req, basePrice)
	}

	res, placeErr := s.bridges.PlaceTradeOrder(ctx, strategy.AccountID, *req)
	if placeErr != nil {
		exec := &Execution{
			SignalID: sig.ID, AccountID: strategy.AccountID, StrategyID: &strategy.ID,
			Symbol: sig.Symbol, BrokerSymbol: strategy.BrokerSymbol,
			Direction: string(sig.Direction), EntryMode: string(strategy.EntryMode),
			OrderType: req.Type, Volume: req.Volume, RequestedPrice: req.Price, SL: req.SL, TP: req.TP,
			Status: "failed", LastError: strPtr(placeErr.Error()), RequestPayload: requestRaw,
		}
		_ = s.repo.Insert(ctx, exec)
		return placeErr
	}

	status := "pending"
	if res.Filled || res.Status == "open" || res.Status == "filled" || res.Status == "position" || res.PositionTicket > 0 {
		status = "open"
	}
	var ticket, posTicket *int64
	if res.Ticket > 0 {
		t := res.Ticket
		ticket = &t
	}
	if res.PositionTicket > 0 {
		p := res.PositionTicket
		posTicket = &p
	} else if status == "open" && res.Ticket > 0 {
		p := res.Ticket
		posTicket = &p
	}
	responseRaw, _ := json.Marshal(res.Raw)
	exec := &Execution{
		SignalID: sig.ID, AccountID: strategy.AccountID, StrategyID: &strategy.ID,
		Symbol: sig.Symbol, BrokerSymbol: strategy.BrokerSymbol,
		Direction: string(sig.Direction), EntryMode: string(strategy.EntryMode),
		OrderType: req.Type, Volume: req.Volume, RequestedPrice: req.Price, SL: req.SL, TP: req.TP,
		Ticket: ticket, PositionTicket: posTicket, Status: status,
		RequestPayload: requestRaw, ResponsePayload: responseRaw,
	}
	if err := s.repo.Insert(ctx, exec); err != nil {
		return err
	}
	// Resolve market orders immediately: some bridge responses only return the
	// order ticket, so confirm via order/position status instead of waiting for
	// the periodic sync worker.
	if exec.Status == "pending" {
		s.processPending(ctx, []*Execution{exec}, &SyncResult{})
	}
	if strategy.ExitMode == mt5Model.ExitModeTrailing && exec.Status == "open" && executionPositionTicket(exec) > 0 {
		if err := s.startTrailing(ctx, strategy.AccountID, executionPositionTicket(exec), strategy); err != nil {
			_ = s.repo.UpdateError(ctx, exec.ID, strPtr("start trailing: "+err.Error()))
		} else {
			_ = s.repo.MarkTrailingStarted(ctx, exec.ID, true)
		}
	}
	return nil
}

func (s *Service) modifyExisting(ctx context.Context, existing *Execution, strategy *mt5Model.Strategy, req *mt5Service.TradeOrderRequest, basePrice float64) error {
	var err error
	if existing.Status == "pending" && existing.Ticket != nil && *existing.Ticket > 0 {
		err = s.bridges.ModifyTradeOrder(ctx, existing.AccountID, *existing.Ticket, mt5Service.ModifyTradeOrderRequest{
			Symbol: strategy.BrokerSymbol, Price: req.Price, SL: req.SL, TP: req.TP,
		})
	} else if existing.Status == "open" {
		ticket := executionPositionTicket(existing)
		if ticket > 0 {
			err = s.bridges.ModifyTradePosition(ctx, existing.AccountID, ticket, mt5Service.ModifyTradePositionRequest{
				SL: req.SL, TP: req.TP,
			})
		}
	}
	if err != nil {
		_ = s.repo.UpdateError(ctx, existing.ID, strPtr(err.Error()))
		return err
	}
	price := existing.RequestedPrice
	if existing.Status == "pending" {
		price = req.Price
	}
	_ = basePrice
	return s.repo.UpdateOrderSpec(ctx, existing.ID, price, req.SL, req.TP)
}

func (s *Service) buildOrderRequest(
	ctx context.Context,
	strategy *mt5Model.Strategy,
	bridge *mt5Model.Bridge,
	sig *signalModel.Signal,
) (*mt5Service.TradeOrderRequest, float64, error) {
	entryMode := strategy.EntryMode
	if entryMode == "" {
		entryMode = mt5Model.EntryModeMarket
	}
	var basePrice float64
	var pricePtr *float64
	if entryMode == mt5Model.EntryModePending {
		p, err := signalZonePrice(sig, strategy.EntryPriceRef, sig.Direction)
		if err != nil {
			return nil, 0, err
		}
		basePrice = p
		pricePtr = &p
	} else {
		p, err := s.bridges.MarketPrice(ctx, strategy.AccountID, strategy.BrokerSymbol)
		if err != nil || p <= 0 {
			p, err = signalZonePrice(sig, nil, sig.Direction)
			if err != nil {
				return nil, 0, fmt.Errorf("market price unavailable: %w", err)
			}
		}
		basePrice = p
	}

	tp, err := s.computeTP(ctx, strategy, sig, basePrice, sig.Direction)
	if err != nil {
		return nil, 0, err
	}
	sl, err := s.computeSL(ctx, strategy, basePrice, sig.Direction)
	if err != nil {
		return nil, 0, err
	}

	deviation := bridge.DefaultDeviationPoints
	if deviation <= 0 {
		deviation = 20
	}
	if strategy.MaxSlippagePoints != nil {
		deviation = *strategy.MaxSlippagePoints
	}
	magic := bridge.DefaultMagic
	if magic == 0 {
		magic = 20260101
	}
	comment := bridge.DefaultComment
	if strings.TrimSpace(comment) == "" {
		comment = "mt5bridge"
	}
	comment = truncateRunes(comment, 31)
	req := &mt5Service.TradeOrderRequest{
		Symbol:    strategy.BrokerSymbol,
		Type:      orderTypeFor(sig.Direction, entryMode),
		Volume:    strategy.Lot,
		Price:     pricePtr,
		SL:        sl,
		TP:        tp,
		Deviation: &deviation,
		Magic:     &magic,
		Comment:   comment,
	}
	return req, basePrice, nil
}

func signalZonePrice(sig *signalModel.Signal, ref *mt5Model.EntryPriceRef, dir signalModel.Direction) (float64, error) {
	low, high := 0.0, 0.0
	hasLow, hasHigh := sig.ZoneLow != nil, sig.ZoneHigh != nil
	if hasLow {
		low = *sig.ZoneLow
	}
	if hasHigh {
		high = *sig.ZoneHigh
	}
	if !hasLow && !hasHigh {
		return 0, errors.New("signal zone price is missing")
	}
	if !hasLow {
		low = high
	}
	if !hasHigh {
		high = low
	}
	key := mt5Model.EntryPriceZoneMid
	if ref != nil {
		key = *ref
	}
	// zone_low means "harga terbaik untuk arah order": buy limit memakai
	// boundary bawah, sell limit memakai boundary atas. zone_high adalah sisi
	// sebaliknya. zone_mid tetap rata-rata low/high.
	switch key {
	case mt5Model.EntryPriceZoneLow:
		if dir == signalModel.DirectionSell {
			return high, nil
		}
		return low, nil
	case mt5Model.EntryPriceZoneHigh:
		if dir == signalModel.DirectionSell {
			return low, nil
		}
		return high, nil
	default:
		return (low + high) / 2, nil
	}
}

func (s *Service) computeTP(ctx context.Context, strategy *mt5Model.Strategy, sig *signalModel.Signal, base float64, dir signalModel.Direction) (*float64, error) {
	if strategy.TPMode == nil || strategy.TPValue == nil {
		return nil, nil
	}
	switch *strategy.TPMode {
	case mt5Model.TPModePips:
		point, err := s.requirePoint(ctx, strategy)
		if err != nil {
			return nil, err
		}
		dist := *strategy.TPValue * point * 10
		return priceWithDistance(base, dist, dir, true), nil
	case mt5Model.TPModePercentage:
		dist := base * (*strategy.TPValue) / 100
		return priceWithDistance(base, dist, dir, true), nil
	case mt5Model.TPModeIndex:
		idx := int(*strategy.TPValue)
		if idx < 1 || idx > len(sig.TakeProfitTargets) {
			return nil, fmt.Errorf("signal take_profit target index %d not available", idx)
		}
		v := sig.TakeProfitTargets[idx-1]
		return &v, nil
	default:
		return nil, nil
	}
}

func (s *Service) computeSL(ctx context.Context, strategy *mt5Model.Strategy, base float64, dir signalModel.Direction) (*float64, error) {
	if strategy.SLMode == nil || strategy.SLValue == nil {
		return nil, nil
	}
	switch *strategy.SLMode {
	case mt5Model.SLModePips:
		point, err := s.requirePoint(ctx, strategy)
		if err != nil {
			return nil, err
		}
		dist := *strategy.SLValue * point * 10
		return priceWithDistance(base, dist, dir, false), nil
	case mt5Model.SLModePercentage:
		dist := base * (*strategy.SLValue) / 100
		return priceWithDistance(base, dist, dir, false), nil
	default:
		return nil, nil
	}
}

func (s *Service) requirePoint(ctx context.Context, strategy *mt5Model.Strategy) (float64, error) {
	point, err := s.bridges.SymbolPoint(ctx, strategy.AccountID, strategy.BrokerSymbol)
	if err != nil || point <= 0 {
		// Fallback 0.01 keeps XAU-style symbols usable when symbol info is unavailable.
		return 0.01, nil
	}
	return point, nil
}

func priceWithDistance(base, dist float64, dir signalModel.Direction, isTP bool) *float64 {
	buy := dir == signalModel.DirectionBuy
	if isTP {
		if buy {
			v := base + dist
			return &v
		}
		v := base - dist
		return &v
	}
	if buy {
		v := base - dist
		return &v
	}
	v := base + dist
	return &v
}

func orderTypeFor(dir signalModel.Direction, mode mt5Model.EntryMode) string {
	isBuy := dir == signalModel.DirectionBuy
	if mode == mt5Model.EntryModePending {
		if isBuy {
			return "BUY_LIMIT"
		}
		return "SELL_LIMIT"
	}
	if isBuy {
		return "BUY"
	}
	return "SELL"
}

func (s *Service) startTrailing(ctx context.Context, accountID uuid.UUID, ticket int64, strategy *mt5Model.Strategy) error {
	mode := "points"
	if strategy.TrailUnit != nil && *strategy.TrailUnit != "" {
		mode = string(*strategy.TrailUnit)
	}
	trailMode := "distance"
	if strategy.TrailMode != nil && *strategy.TrailMode != "" {
		trailMode = string(*strategy.TrailMode)
	}
	enabled := true
	req := mt5Service.TrailingRequest{
		Ticket: &ticket, TrailMode: trailMode, Mode: mode, Enabled: &enabled,
		Distance: strategy.TrailDistance, Step: strategy.TrailStep,
		Activation: strategy.TrailActivation, Floor: strategy.TrailFloor,
		BETarget: strategy.TrailBETarget, BEOffset: strategy.TrailBEOffset,
	}
	return s.bridges.StartTrailing(ctx, accountID, req)
}

func (s *Service) closeAccountSymbolExecutions(ctx context.Context, accountID uuid.UUID, symbol, reason string) {
	execs, err := s.repo.ListActiveByAccountSymbol(ctx, accountID, symbol)
	if err != nil {
		return
	}
	s.closeExecutions(ctx, execs, reason)
}

func (s *Service) closeExecutions(ctx context.Context, execs []*Execution, reason string) {
	for _, e := range execs {
		switch e.Status {
		case "pending":
			if e.Ticket != nil && *e.Ticket > 0 {
				if err := s.bridges.CancelTradeOrder(ctx, e.AccountID, *e.Ticket); err != nil {
					_ = s.repo.UpdateError(ctx, e.ID, strPtr("cancel order: "+err.Error()))
					continue
				}
			}
			_ = s.repo.UpdateStatus(ctx, e.ID, "cancelled", strPtr(reason), nil)
		case "open":
			ticket := executionPositionTicket(e)
			if ticket <= 0 {
				continue
			}
			if e.TrailingStarted {
				_ = s.bridges.StopTrailing(ctx, e.AccountID, ticket)
			}
			if err := s.bridges.CloseTradePosition(ctx, e.AccountID, ticket, mt5Service.CloseTradePositionRequest{}); err != nil {
				_ = s.repo.UpdateError(ctx, e.ID, strPtr("close position: "+err.Error()))
				continue
			}
			_ = s.repo.UpdateStatus(ctx, e.ID, "closed", strPtr(reason), nil)
		}
	}
}

func executionPositionTicket(e *Execution) int64 {
	if e == nil {
		return 0
	}
	if e.PositionTicket != nil && *e.PositionTicket > 0 {
		return *e.PositionTicket
	}
	if e.Ticket != nil {
		return *e.Ticket
	}
	return 0
}

// SyncOnce polls bridge status for pending/open executions and fills realized
// P&L for recently closed executions that still miss bridge profit data.
func (s *Service) SyncOnce(ctx context.Context) error {
	s.activeSyncs.Add(1)
	defer s.activeSyncs.Add(-1)
	start := time.Now()
	res := &SyncResult{}

	execs, err := s.repo.ListSyncable(ctx)
	if err != nil {
		s.recordSync(start, res, err)
		return err
	}
	s.processPending(ctx, execs, res)
	s.syncPositionGroups(ctx, filterPositionExecs(execs), false, res)

	missing, err := s.repo.ListClosedMissingProfitAll(ctx)
	if err != nil {
		s.recordSync(start, res, err)
		return err
	}
	s.syncPositionGroups(ctx, missing, true, res)
	s.recordSync(start, res, nil)
	return nil
}

func (s *Service) recordSync(start time.Time, res *SyncResult, err error) {
	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	s.lastSyncAt = time.Now()
	s.lastSyncDur = time.Since(start)
	if res != nil {
		s.lastSynced = res.SyncedPositions + res.ReconciledPositions
		s.lastFailed = res.UnmatchedPositions
	}
	if err != nil {
		s.lastSyncErr = err.Error()
	} else {
		s.lastSyncErr = ""
	}
}

func filterPositionExecs(execs []*Execution) []*Execution {
	out := make([]*Execution, 0, len(execs))
	for _, e := range execs {
		if e != nil && e.Status == "open" && executionPositionTicket(e) > 0 {
			out = append(out, e)
		}
	}
	return out
}

func (s *Service) processPending(ctx context.Context, execs []*Execution, res *SyncResult) {
	groups := make(map[uuid.UUID][]*Execution)
	for _, e := range execs {
		if e == nil || e.Status != "pending" || e.Ticket == nil || *e.Ticket <= 0 {
			continue
		}
		groups[e.AccountID] = append(groups[e.AccountID], e)
	}
	for accountID, list := range groups {
		ticketSet := make(map[int64]struct{}, len(list))
		tickets := make([]int64, 0, len(list))
		for _, e := range list {
			if _, ok := ticketSet[*e.Ticket]; !ok {
				ticketSet[*e.Ticket] = struct{}{}
				tickets = append(tickets, *e.Ticket)
			}
		}
		statusMap := make(map[int64]mt5Service.TradeOrderStatus, len(tickets))
		failedTickets := make(map[int64]bool)
		for i := 0; i < len(tickets); i += 100 {
			end := i + 100
			if end > len(tickets) {
				end = len(tickets)
			}
			statuses, err := s.bridges.TradeOrderStatuses(ctx, accountID, tickets[i:end])
			if err != nil {
				for _, t := range tickets[i:end] {
					failedTickets[t] = true
				}
				for _, e := range list {
					if e.Ticket != nil && failedTickets[*e.Ticket] {
						_ = s.repo.UpdateError(ctx, e.ID, strPtr("sync order: "+err.Error()))
					}
				}
				continue
			}
			for _, st := range statuses {
				statusMap[st.Ticket] = st
			}
		}
		// Some market orders are already positions even when the order-status
		// endpoint reports active/not_found or the bridge response only carried
		// the order ticket. Check position status as a fallback before deciding.
		// Always check positions for pending executions: some bridges keep
		// reporting a filled limit order as active, while its position already
		// exists and P&L moves. Position status is the source of truth.
		posTicketSet := make(map[int64]struct{}, len(list))
		posTickets := make([]int64, 0, len(list))
		addPosTicket := func(t int64) {
			if t <= 0 {
				return
			}
			if _, seen := posTicketSet[t]; seen {
				return
			}
			posTicketSet[t] = struct{}{}
			posTickets = append(posTickets, t)
		}
		for _, e := range list {
			if e.Ticket == nil || *e.Ticket <= 0 {
				continue
			}
			addPosTicket(*e.Ticket)
			if st, ok := statusMap[*e.Ticket]; ok && st.PositionID > 0 {
				addPosTicket(st.PositionID)
			}
		}
		posStatus := make(map[int64]*mt5Service.TradePositionStatus, len(posTickets))
		for i := 0; i < len(posTickets); i += 100 {
			end := i + 100
			if end > len(posTickets) {
				end = len(posTickets)
			}
			statuses, err := s.bridges.TradePositionStatuses(ctx, accountID, posTickets[i:end])
			if err != nil {
				continue
			}
			for j := range statuses {
				st := statuses[j]
				if st.Ticket > 0 {
					posStatus[st.Ticket] = &st
				}
			}
		}

		claimedTickets := make(map[int64]bool)
		for _, oe := range execs {
			if oe != nil && oe.AccountID == accountID && oe.Status == "open" {
				if t := executionPositionTicket(oe); t > 0 {
					claimedTickets[t] = true
				}
			}
		}
		var openPositions []mt5Service.TradePositionStatus
		openPositionsLoaded := false
		loadOpenPositions := func() []mt5Service.TradePositionStatus {
			if !openPositionsLoaded {
				openPositionsLoaded = true
				if all, err := s.repo.ListActiveByAccount(ctx, accountID); err == nil {
					for _, oe := range all {
						if oe != nil && oe.Status == "open" {
							if t := executionPositionTicket(oe); t > 0 {
								claimedTickets[t] = true
							}
						}
					}
				}
				if list, err := s.bridges.TradeAccountPositions(ctx, accountID); err == nil {
					openPositions = list
				}
			}
			return openPositions
		}

		for _, e := range list {
			if e.Ticket == nil || *e.Ticket <= 0 {
				continue
			}
			ticket := *e.Ticket
			st, statusOK := statusMap[ticket]
			if !statusOK {
				st = mt5Service.TradeOrderStatus{Ticket: ticket, Status: "not_found"}
			}
			ps := posStatus[ticket]
			if ps == nil && st.PositionID > 0 {
				ps = posStatus[st.PositionID]
			}
			if ps == nil || strings.EqualFold(ps.Status, "not_found") || ps.Status == "" {
				if match := matchOpenPositionForExecution(e, st, loadOpenPositions(), claimedTickets); match != nil {
					ps = match
				}
			}
			if ps != nil {
				if ps.Ticket > 0 {
					claimedTickets[ps.Ticket] = true
				}
				switch strings.ToLower(ps.Status) {
				case "open":
					posID := ticket
					if ps.Ticket > 0 {
						posID = ps.Ticket
					} else if st.PositionID > 0 {
						posID = st.PositionID
					}
					openPrice := optionalFloat(ps.PriceOpen)
					p := posID
					if err := s.repo.UpdateResult(ctx, e.ID, nil, &p, "open", nil, nil, nil); err == nil {
						e.PositionTicket = &p
						e.Status = "open"
						e.OpenPrice = openPrice
						_ = s.repo.EnsureOpenInfo(ctx, e.ID, openPrice)
						res.addSynced()
					} else {
						s.logger.Warn("mark pending execution open failed", "execution_id", e.ID, "ticket", ticket, "error", err)
					}
					s.ensureTrailing(ctx, e, posID)
					continue
				case "closed":
					openPrice := optionalFloat(ps.PriceOpen)
					closePrice := optionalFloat(ps.PriceClose)
					profit := ps.Profit
					net := ps.NetProfit
					reason := reasonFromProfit(net, ps.Comment)
					if err := s.repo.UpdateClosedSnapshot(ctx, e.ID, reason, openPrice, closePrice, &profit, &net, time.Now()); err == nil {
						e.Status = "closed"
						res.addSynced()
					}
					continue
				}
			}
			if !statusOK && failedTickets[ticket] {
				// Status APIs failed (network/validation); leave pending and
				// retry on the next tick instead of cancelling the execution.
				continue
			}
			switch st.Status {
			case "filled", "partial", "partially_filled", "open":
				posID := st.PositionID
				if posID <= 0 {
					posID = ticket
				}
				p := posID
				openPrice := optionalFloat(st.PriceOpen)
				if err := s.repo.UpdateResult(ctx, e.ID, nil, &p, "open", nil, nil, nil); err == nil {
					e.PositionTicket = &p
					e.Status = "open"
					e.OpenPrice = openPrice
					_ = s.repo.EnsureOpenInfo(ctx, e.ID, openPrice)
					res.addSynced()
				} else {
					s.logger.Warn("mark pending execution open failed", "execution_id", e.ID, "ticket", ticket, "error", err)
				}
				s.ensureTrailing(ctx, e, posID)
			case "active", "placed":
				// Pending limit order still active.
			case "cancelled", "canceled", "expired", "rejected", "not_found":
				_ = s.repo.UpdateStatus(ctx, e.ID, "cancelled", strPtr(st.Status), nil)
				e.Status = "cancelled"
				res.addSynced()
			}
		}
	}
}

func matchOpenPositionForExecution(
	e *Execution,
	st mt5Service.TradeOrderStatus,
	positions []mt5Service.TradePositionStatus,
	claimed map[int64]bool,
) *mt5Service.TradePositionStatus {
	if e == nil || len(positions) == 0 {
		return nil
	}
	for i := range positions {
		p := &positions[i]
		if !strings.EqualFold(p.Status, "open") {
			continue
		}
		if claimed[p.Ticket] {
			continue
		}
		if e.Ticket != nil && p.Ticket == *e.Ticket {
			return p
		}
		if st.PositionID > 0 && p.Ticket == st.PositionID {
			return p
		}
	}
	magic := int64(0)
	if len(e.RequestPayload) > 0 {
		var req struct {
			Magic int64 `json:"magic"`
		}
		if err := json.Unmarshal(e.RequestPayload, &req); err == nil {
			magic = req.Magic
		}
	}
	side := "BUY"
	if strings.EqualFold(e.Direction, "sell") {
		side = "SELL"
	}
	var candidates []*mt5Service.TradePositionStatus
	for i := range positions {
		p := &positions[i]
		if !strings.EqualFold(p.Status, "open") || claimed[p.Ticket] {
			continue
		}
		if p.Symbol != "" && !strings.EqualFold(p.Symbol, e.BrokerSymbol) {
			continue
		}
		if p.Type != "" && !strings.EqualFold(p.Type, side) {
			continue
		}
		if p.Volume > 0 && e.Volume > 0 && absFloat(p.Volume-e.Volume) > 0.0001 {
			continue
		}
		if magic > 0 && p.Magic > 0 && p.Magic != magic {
			continue
		}
		candidates = append(candidates, p)
	}
	if len(candidates) == 1 {
		return candidates[0]
	}
	return nil
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (s *Service) ensureTrailing(ctx context.Context, e *Execution, positionTicket int64) {
	if e == nil || e.TrailingStarted || e.StrategyID == nil || positionTicket <= 0 {
		return
	}
	st, err := s.strategies.FindByIDUnscoped(ctx, *e.StrategyID)
	if err != nil || st == nil || st.ExitMode != mt5Model.ExitModeTrailing {
		return
	}
	if err := s.startTrailing(ctx, e.AccountID, positionTicket, st); err != nil {
		_ = s.repo.UpdateError(ctx, e.ID, strPtr("start trailing: "+err.Error()))
		return
	}
	_ = s.repo.MarkTrailingStarted(ctx, e.ID, true)
	e.TrailingStarted = true
}

func (s *Service) syncPositionGroups(ctx context.Context, execs []*Execution, missing bool, res *SyncResult) {
	groups := make(map[uuid.UUID][]*Execution)
	for _, e := range execs {
		if e == nil || executionPositionTicket(e) <= 0 {
			continue
		}
		groups[e.AccountID] = append(groups[e.AccountID], e)
	}
	const maxParallel = 4
	sem := make(chan struct{}, maxParallel)
	var wg sync.WaitGroup
	for accountID, list := range groups {
		accountID, list := accountID, list
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			s.syncAccountPositionGroup(ctx, accountID, list, missing, res)
		}()
	}
	wg.Wait()
}

func (s *Service) syncAccountPositionGroup(ctx context.Context, accountID uuid.UUID, list []*Execution, missing bool, res *SyncResult) {
	ticketSet := make(map[int64]struct{}, len(list))
	tickets := make([]int64, 0, len(list))
	for _, e := range list {
		t := executionPositionTicket(e)
		if _, seen := ticketSet[t]; seen {
			continue
		}
		ticketSet[t] = struct{}{}
		tickets = append(tickets, t)
	}
	statusByTicket := make(map[int64]*mt5Service.TradePositionStatus, len(tickets))
	failedTickets := make(map[int64]bool)
	for i := 0; i < len(tickets); i += 100 {
		end := i + 100
		if end > len(tickets) {
			end = len(tickets)
		}
		statuses, err := s.bridges.TradePositionStatuses(ctx, accountID, tickets[i:end])
		if err != nil {
			for _, t := range tickets[i:end] {
				failedTickets[t] = true
			}
			for _, e := range list {
				if failedTickets[executionPositionTicket(e)] {
					_ = s.repo.UpdateError(ctx, e.ID, strPtr("sync position: "+err.Error()))
				}
			}
			continue
		}
		for j := range statuses {
			st := statuses[j]
			statusByTicket[st.Ticket] = &st
		}
	}

	var deals []mt5Service.TradeDeal
	dealsLoaded := false
	loadDeals := func() []mt5Service.TradeDeal {
		if !dealsLoaded {
			dealsLoaded = true
			if got, err := s.bridges.TradeHistoryDeals(ctx, accountID); err == nil {
				deals = got
			}
		}
		return deals
	}

	for _, e := range list {
		ticket := executionPositionTicket(e)
		if failedTickets[ticket] {
			continue
		}
		ps := statusByTicket[ticket]
		if ps == nil || strings.EqualFold(ps.Status, "not_found") || ps.Status == "" {
			if deal, ok := matchTradeDeal(loadDeals(), e, ticket); ok {
				s.applyClosedDeal(ctx, e, deal, missing, res)
				continue
			}
			if missing {
				_ = s.repo.IncrementProfitSyncAttempt(ctx, e.ID)
				res.addUnmatched()
				continue
			}
			if e.RunningProfit != nil {
				p := *e.RunningProfit
				_ = s.repo.UpdateClosedSnapshot(ctx, e.ID, reasonFromProfit(p, ""), nil, nil, nil, &p, time.Now())
			} else {
				_ = s.repo.UpdateClosedSnapshot(ctx, e.ID, "broker", nil, nil, nil, nil, time.Now())
			}
			res.addSynced()
			continue
		}

		switch strings.ToLower(ps.Status) {
		case "open":
			// Only persist once: pending -> open and/or fill a missing entry
			// price. Running profit stays live in the UI, not in the database.
			if e.Status != "open" || e.OpenPrice == nil {
				openPrice := optionalFloat(ps.PriceOpen)
				if err := s.repo.EnsureOpenInfo(ctx, e.ID, openPrice); err == nil {
					e.Status = "open"
					e.OpenPrice = openPrice
					res.addSynced()
				}
			}
			if e.Status == "open" {
				s.ensureTrailing(ctx, e, ticket)
			}
		case "closed":
			openPrice := optionalFloat(ps.PriceOpen)
			closePrice := optionalFloat(ps.PriceClose)
			profit := ps.Profit
			net := ps.NetProfit
			reason := reasonFromProfit(net, ps.Comment)
			if err := s.repo.UpdateClosedSnapshot(ctx, e.ID, reason, openPrice, closePrice, &profit, &net, time.Now()); err == nil {
				e.Status = "closed"
				if missing {
					res.addReconciled()
				} else {
					res.addSynced()
				}
			}
		}
	}
}

func matchTradeDeal(deals []mt5Service.TradeDeal, e *Execution, ticket int64) (mt5Service.TradeDeal, bool) {
	var best mt5Service.TradeDeal
	found := false
	for _, d := range deals {
		match := d.PositionID == ticket || d.OrderTicket == ticket || d.Ticket == ticket
		if !match && e != nil && e.Ticket != nil && *e.Ticket > 0 {
			match = d.PositionID == *e.Ticket || d.OrderTicket == *e.Ticket
		}
		if !match {
			continue
		}
		if !found || d.Ticket > best.Ticket {
			best = d
			found = true
		}
	}
	return best, found
}

func (s *Service) applyClosedDeal(ctx context.Context, e *Execution, deal mt5Service.TradeDeal, missing bool, res *SyncResult) {
	profit := deal.Profit
	net := deal.Profit
	closePrice := optionalFloat(deal.Price)
	reason := reasonFromProfit(deal.Profit, deal.Reason)
	if err := s.repo.UpdateClosedSnapshot(ctx, e.ID, reason, nil, closePrice, &profit, &net, time.Now()); err == nil {
		e.Status = "closed"
		if res != nil {
			if missing {
				res.addReconciled()
			} else {
				res.addSynced()
			}
		}
	}
}

func optionalFloat(v float64) *float64 {
	if v == 0 {
		return nil
	}
	out := v
	return &out
}

func reasonFromProfit(profit float64, comment string) string {
	if profit < 0 {
		return "sl"
	}
	if profit > 0 {
		return "tp"
	}
	c := strings.ToLower(comment)
	switch {
	case strings.Contains(c, "tp"), strings.Contains(c, "take"), strings.Contains(c, "profit"):
		return "tp"
	case strings.Contains(c, "sl"), strings.Contains(c, "stop"):
		return "sl"
	}
	return "broker"
}

func (s *Service) RunWorker(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			syncCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
			err := s.SyncOnce(syncCtx)
			cancel()
			if err != nil {
				s.logger.Warn("execution sync failed", "error", err)
			}
		}
	}
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func strPtr(s string) *string { return &s }
