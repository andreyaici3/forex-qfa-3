package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/andreyaici3/forex-qfa-3/internal/signal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type mockSignalRepository struct {
	signals   map[uuid.UUID]*model.Signal
	hits      map[uuid.UUID][]*model.SignalTPHit
	createErr error
	recordErr error
}

func newMockSignalRepository() *mockSignalRepository {
	return &mockSignalRepository{
		signals: make(map[uuid.UUID]*model.Signal),
		hits:    make(map[uuid.UUID][]*model.SignalTPHit),
	}
}

func (r *mockSignalRepository) FindActive(
	ctx context.Context,
	chatID string,
	symbol string,
) (*model.Signal, error) {
	var latest *model.Signal

	for _, signal := range r.signals {
		if signal.ChatID != chatID || signal.Symbol != symbol || signal.Status != model.StatusActive {
			continue
		}
		if latest == nil || signal.CreatedAt.After(latest.CreatedAt) {
			latest = signal
		}
	}

	return latest, nil
}

func (r *mockSignalRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Signal, error) {
	return r.signals[id], nil
}

func (r *mockSignalRepository) List(ctx context.Context, filter repository.ListFilter) ([]*model.Signal, error) {
	result := make([]*model.Signal, 0)
	for _, signal := range r.signals {
		if filter.Status != "" && string(signal.Status) != filter.Status {
			continue
		}
		if filter.Symbol != "" && signal.Symbol != filter.Symbol {
			continue
		}
		if filter.ChatID != "" && signal.ChatID != filter.ChatID {
			continue
		}
		result = append(result, signal)
	}
	return result, nil
}

func (r *mockSignalRepository) Create(ctx context.Context, signal *model.Signal) error {
	if r.createErr != nil {
		return r.createErr
	}
	if signal.CreatedAt.IsZero() {
		signal.CreatedAt = time.Now().UTC()
	}
	signal.UpdatedAt = signal.CreatedAt
	copied := *signal
	r.signals[signal.ID] = &copied
	return nil
}

func (r *mockSignalRepository) UpdateEntry(ctx context.Context, signal *model.Signal) error {
	signal.UpdatedAt = time.Now().UTC()
	copied := *signal
	r.signals[signal.ID] = &copied
	return nil
}

func (r *mockSignalRepository) CloseAndCreate(
	ctx context.Context,
	previous *model.Signal,
	next *model.Signal,
) error {
	if previous != nil {
		if existing, ok := r.signals[previous.ID]; ok {
			existing.Status = model.StatusClosed
			existing.CloseReason = previous.CloseReason
			existing.ClosedBySignalID = previous.ClosedBySignalID
			existing.ClosedAt = previous.ClosedAt
			existing.UpdatedAt = time.Now().UTC()
		}
	}
	next.UpdatedAt = next.CreatedAt
	copied := *next
	r.signals[next.ID] = &copied
	return nil
}

func (r *mockSignalRepository) RecordTPHit(
	ctx context.Context,
	signalID uuid.UUID,
	direction model.Direction,
	tpIndex *int,
	hitTP string,
	pips *float64,
	rawPayload []byte,
) (*model.SignalTPHit, bool, error) {
	if r.recordErr != nil {
		return nil, false, r.recordErr
	}
	signal, ok := r.signals[signalID]
	if !ok || signal.Status != model.StatusActive || signal.Direction != direction {
		return nil, false, pgx.ErrNoRows
	}

	for _, existing := range r.hits[signalID] {
		if tpIndex != nil && existing.TPNumber == *tpIndex {
			return existing, true, nil
		}
		if pips != nil && existing.Pips != nil && *existing.Pips == *pips {
			return existing, true, nil
		}
	}

	tpNumber := signal.HitTPCount + 1
	if tpIndex != nil {
		tpNumber = *tpIndex
	}
	if tpNumber > signal.HitTPCount {
		if pips != nil {
			signal.TotalPips = *pips
		}
		signal.HitTPCount = tpNumber
	} else if tpIndex == nil {
		signal.HitTPCount++
	}
	if len(signal.TakeProfitTargets) > 0 && tpNumber >= len(signal.TakeProfitTargets) {
		reason := "full_tp"
		closedAt := time.Now().UTC()
		signal.Status = model.StatusClosed
		signal.CloseReason = &reason
		signal.ClosedAt = &closedAt
	}
	signal.UpdatedAt = time.Now().UTC()

	var pipsCopy *float64
	if pips != nil {
		v := *pips
		pipsCopy = &v
	}

	hit := &model.SignalTPHit{
		ID:         uuid.New(),
		SignalID:   signalID,
		TPNumber:   tpNumber,
		HitTP:      hitTP,
		Pips:       pipsCopy,
		RawPayload: json.RawMessage(rawPayload),
		CreatedAt:  time.Now().UTC(),
	}
	r.hits[signalID] = append(r.hits[signalID], hit)
	return hit, false, nil
}

func (r *mockSignalRepository) ListHits(ctx context.Context, signalID uuid.UUID) ([]*model.SignalTPHit, error) {
	return r.hits[signalID], nil
}

func TestIngestEntryCreatesActiveSignal(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)
	payload := json.RawMessage(`{"symbol":"NASDAQ","zone":"Buy Zone: 27851.8 - 27873.3","direction":"Sell","take_profit":"Target: 27830.4 - 27787.5 - 27465.7","chat_id":"1234567890"}`)

	result, err := svc.Ingest(context.Background(), IngestInput{
		Symbol:     "NASDAQ",
		ChatID:     "1234567890",
		Zone:       "Buy Zone: 27851.8 - 27873.3",
		Direction:  "Sell",
		TakeProfit: "Target: 27830.4 - 27787.5 - 27465.7",
		RawPayload: payload,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Action != "entry_created" {
		t.Fatalf("expected action entry_created, got %q", result.Action)
	}

	signal := result.Signal
	if signal.Symbol != "NASDAQ" || signal.ChatID != "1234567890" {
		t.Fatalf("unexpected identity: %+v", signal)
	}
	if signal.Direction != model.DirectionSell {
		t.Fatalf("expected sell direction, got %q", signal.Direction)
	}
	if signal.Status != model.StatusActive {
		t.Fatalf("expected active status, got %q", signal.Status)
	}
	if signal.ZoneLow == nil || *signal.ZoneLow != 27851.8 || signal.ZoneHigh == nil || *signal.ZoneHigh != 27873.3 {
		t.Fatalf("unexpected zone: low=%v high=%v", signal.ZoneLow, signal.ZoneHigh)
	}
	if len(signal.TakeProfitTargets) != 3 || signal.TakeProfitTargets[0] != 27830.4 || signal.TakeProfitTargets[2] != 27465.7 {
		t.Fatalf("unexpected targets: %v", signal.TakeProfitTargets)
	}
	if string(signal.RawPayload) != string(payload) {
		t.Fatalf("raw payload not stored: %s", signal.RawPayload)
	}
}

func TestIngestSameDirectionUpdatesActiveSignal(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	first, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "Buy",
		Zone: "Buy Zone: 3600 - 3610", TakeProfit: "Target: 3620 - 3630",
	})
	if err != nil {
		t.Fatalf("first entry: %v", err)
	}

	if _, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "Buy", HitTP: "Profit : +20 PIPS",
	}); err != nil {
		t.Fatalf("hit tp: %v", err)
	}

	second, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "BUY",
		Zone: "Buy Zone: 3595 - 3605", TakeProfit: "Target: 3615 - 3625",
	})
	if err != nil {
		t.Fatalf("second entry: %v", err)
	}

	if second.Action != "entry_updated" {
		t.Fatalf("expected entry_updated, got %q", second.Action)
	}
	if second.Signal.ID != first.Signal.ID {
		t.Fatalf("expected same signal ID, got %s vs %s", second.Signal.ID, first.Signal.ID)
	}
	if second.Signal.HitTPCount != 1 {
		t.Fatalf("expected hit count preserved, got %d", second.Signal.HitTPCount)
	}
	if second.Signal.ZoneHigh == nil || *second.Signal.ZoneHigh != 3605 {
		t.Fatalf("expected updated zone, got %+v", second.Signal)
	}
}

func TestIngestOppositeDirectionClosesPreviousSignal(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	first, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "Buy",
		Zone: "Buy Zone: 27550 - 27528.5", TakeProfit: "Target: 27571.5 - 27592.9",
	})
	if err != nil {
		t.Fatalf("first entry: %v", err)
	}

	second, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "Sell",
		Zone: "Buy Zone: 27851.8 - 27873.3", TakeProfit: "Target: 27830.4 - 27808.9",
	})
	if err != nil {
		t.Fatalf("second entry: %v", err)
	}

	if second.Action != "opposite_closed_and_entry_created" {
		t.Fatalf("expected opposite action, got %q", second.Action)
	}
	previous := second.PreviousSignal
	if previous == nil || previous.ID != first.Signal.ID {
		t.Fatalf("unexpected previous signal: %+v", previous)
	}
	if previous.Status != model.StatusClosed {
		t.Fatalf("expected previous closed, got %q", previous.Status)
	}
	if previous.CloseReason == nil || *previous.CloseReason != "opposite" {
		t.Fatalf("expected close_reason opposite, got %v", previous.CloseReason)
	}
	if previous.ClosedBySignalID == nil || *previous.ClosedBySignalID != second.Signal.ID {
		t.Fatalf("expected closed_by_signal_id to new signal, got %v", previous.ClosedBySignalID)
	}
	if previous.ClosedAt == nil {
		t.Fatal("expected closed_at set")
	}
	if second.Signal.Direction != model.DirectionSell || second.Signal.Status != model.StatusActive {
		t.Fatalf("unexpected new signal: %+v", second.Signal)
	}
}

func TestIngestOppositeDirectionAlternatesWithoutDuplicateActive(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	first, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "buy",
		Zone: "3595 - 3605", TakeProfit: "3615 - 3625",
	})
	if err != nil {
		t.Fatalf("first entry: %v", err)
	}

	// Same direction repeated must update, not create another signal.
	again, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "long",
		Zone: "3596 - 3606", TakeProfit: "3616 - 3626",
	})
	if err != nil {
		t.Fatalf("same direction entry: %v", err)
	}
	if again.Action != "entry_updated" || again.Signal.ID != first.Signal.ID {
		t.Fatalf("same direction must update existing: %+v", again)
	}
	if len(repo.signals) != 1 {
		t.Fatalf("expected 1 signal after same direction, got %d", len(repo.signals))
	}

	second, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "sell",
		Zone: "3580 - 3590", TakeProfit: "3570 - 3560",
	})
	if err != nil {
		t.Fatalf("second entry: %v", err)
	}
	if second.Action != "opposite_closed_and_entry_created" {
		t.Fatalf("expected opposite action, got %q", second.Action)
	}
	if repo.signals[first.Signal.ID].Status != model.StatusClosed {
		t.Fatal("first signal must be closed")
	}

	third, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "buy",
		Zone: "3575 - 3585", TakeProfit: "3595 - 3605",
	})
	if err != nil {
		t.Fatalf("third entry: %v", err)
	}
	if third.Action != "opposite_closed_and_entry_created" {
		t.Fatalf("expected opposite action, got %q", third.Action)
	}
	if repo.signals[second.Signal.ID].Status != model.StatusClosed {
		t.Fatal("second signal must be closed")
	}
	if third.Signal.Status != model.StatusActive {
		t.Fatalf("third signal must be active: %+v", third.Signal)
	}

	activeCount := 0
	for _, signal := range repo.signals {
		if signal.Status == model.StatusActive {
			activeCount++
		}
	}
	if activeCount != 1 || len(repo.signals) != 3 {
		t.Fatalf("expected 3 signals with 1 active, got total=%d active=%d", len(repo.signals), activeCount)
	}
}

func TestIngestTPHitRecordsSequentialHits(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	entry, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "Sell",
		Zone: "Buy Zone: 27851.8 - 27873.3", TakeProfit: "Target: 27830.4 - 27787.5",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}

	first, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "short", HitTP: "Profit : +66.3 PIPS",
	})
	if err != nil {
		t.Fatalf("first hit: %v", err)
	}
	if first.Action != "tp_hit_recorded" {
		t.Fatalf("expected tp_hit_recorded, got %q", first.Action)
	}
	if first.Hit == nil || first.Hit.TPNumber != 1 || first.Hit.Pips == nil || *first.Hit.Pips != 66.3 {
		t.Fatalf("unexpected first hit: %+v", first.Hit)
	}
	if first.Signal.ID != entry.Signal.ID || first.Signal.HitTPCount != 1 || first.Signal.TotalPips != 66.3 {
		t.Fatalf("unexpected signal after first hit: %+v", first.Signal)
	}

	second, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "short", HitTP: "Profit : -12.5 PIPS",
	})
	if err != nil {
		t.Fatalf("second hit: %v", err)
	}
	if second.Hit.TPNumber != 2 || second.Hit.Pips == nil || *second.Hit.Pips != -12.5 {
		t.Fatalf("unexpected second hit: %+v", second.Hit)
	}
	if second.Signal.HitTPCount != 2 || second.Signal.TotalPips != -12.5 {
		t.Fatalf("unexpected totals: count=%d pips=%v", second.Signal.HitTPCount, second.Signal.TotalPips)
	}
}

func TestIngestTPHitWithoutActiveSignal(t *testing.T) {
	svc := NewSignalService(newMockSignalRepository())

	_, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "short", HitTP: "Profit : +10 PIPS",
	})
	if !errors.Is(err, ErrActiveSignalNotFound) {
		t.Fatalf("expected ErrActiveSignalNotFound, got %v", err)
	}
}

func TestIngestValidationErrors(t *testing.T) {
	tests := []struct {
		name  string
		input IngestInput
	}{
		{name: "missing symbol", input: IngestInput{ChatID: "c", Direction: "buy", Zone: "1 - 2", TakeProfit: "3"}},
		{name: "missing chat id", input: IngestInput{Symbol: "XAUUSD", Direction: "buy", Zone: "1 - 2", TakeProfit: "3"}},
		{name: "invalid direction", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", Direction: "hold", Zone: "1 - 2", TakeProfit: "3"}},
		{name: "missing zone", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", Direction: "buy", TakeProfit: "3"}},
		{name: "zone without price", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", Direction: "buy", Zone: "Buy Zone", TakeProfit: "3"}},
		{name: "missing take profit", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", Direction: "buy", Zone: "1 - 2"}},
		{name: "take profit without target", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", Direction: "buy", Zone: "1 - 2", TakeProfit: "Target:"}},
		{name: "hit tp without pips", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", Direction: "sell", HitTP: "Profit : -"}},
		{name: "hit tp without direction", input: IngestInput{Symbol: "XAUUSD", ChatID: "c", HitTP: "Profit : +10 PIPS"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := NewSignalService(newMockSignalRepository())
			_, err := svc.Ingest(context.Background(), test.input)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestIngestHitTPDirectionProtectionAndAliases(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	entry, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "Sell",
		Zone: "Buy Zone: 3600 - 3610", TakeProfit: "Target: 3580 - 3570",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}

	_, err = svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "long", HitTP: "Profit : +10 PIPS",
	})
	if !errors.Is(err, ErrSignalDirectionMismatch) {
		t.Fatalf("expected ErrSignalDirectionMismatch, got %v", err)
	}
	if repo.signals[entry.Signal.ID].HitTPCount != 0 {
		t.Fatalf("mismatched hit must not increment count, got %d", repo.signals[entry.Signal.ID].HitTPCount)
	}

	result, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "short", HitTP: "Profit : +56 PIPS",
	})
	if err != nil {
		t.Fatalf("expected short alias to match sell signal, got %v", err)
	}
	if result.Action != "tp_hit_recorded" || result.Signal.HitTPCount != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestIngestEntryDirectionAliasNormalized(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	result, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUUSD", ChatID: "c1", Direction: "long",
		Zone: "Buy Zone: 3600 - 3610", TakeProfit: "Target: 3620 - 3630",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}
	if result.Signal.Direction != model.DirectionBuy {
		t.Fatalf("expected long alias normalized to buy, got %q", result.Signal.Direction)
	}
}

func TestIngestTPHitDuplicateByPipsWithoutTPIndex(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	entry, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "Sell",
		Zone: "Buy Zone: 27851.8 - 27873.3", TakeProfit: "Target: 27830.4 - 27787.5",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}

	first, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "short", HitTP: "Profit : +26.3 PIPS",
	})
	if err != nil || first.Action != "tp_hit_recorded" {
		t.Fatalf("first hit: result=%+v err=%v", first, err)
	}

	second, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "NASDAQ", ChatID: "c1", Direction: "short", HitTP: "Profit : +26.3 PIPS",
	})
	if err != nil {
		t.Fatalf("duplicate hit: %v", err)
	}
	if second.Action != "tp_hit_duplicate" {
		t.Fatalf("expected tp_hit_duplicate, got %q", second.Action)
	}
	signal := repo.signals[entry.Signal.ID]
	if signal.HitTPCount != 1 || signal.TotalPips != 26.3 || len(repo.hits[entry.Signal.ID]) != 1 {
		t.Fatalf("duplicate must not increment: count=%d pips=%v hits=%d", signal.HitTPCount, signal.TotalPips, len(repo.hits[entry.Signal.ID]))
	}
}

func TestIngestTPHitDuplicateByTPIndex(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	entry, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "Sell",
		Zone: "Buy Zone: 3632.5 - 3635.18", TakeProfit: "Target: 3627.14 - 3624.46 - 3621.78",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}

	first, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "short", HitTP: "Profit : +56 PIPS", TPIndex: "1",
	})
	if err != nil || first.Action != "tp_hit_recorded" || first.Hit.TPNumber != 1 {
		t.Fatalf("first hit: result=%+v err=%v", first, err)
	}

	dup, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "short", HitTP: "Profit : +56 PIPS", TPIndex: "1",
	})
	if err != nil || dup.Action != "tp_hit_duplicate" {
		t.Fatalf("duplicate tp_index: result=%+v err=%v", dup, err)
	}

	second, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "short", HitTP: "Profit : +120 PIPS", TPIndex: "2",
	})
	if err != nil || second.Action != "tp_hit_recorded" || second.Hit.TPNumber != 2 {
		t.Fatalf("second hit: result=%+v err=%v", second, err)
	}

	again, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "short", HitTP: "Profit : +120 PIPS", TPIndex: "2",
	})
	if err != nil || again.Action != "tp_hit_duplicate" {
		t.Fatalf("repeat TP2 must duplicate: result=%+v err=%v", again, err)
	}

	signal := repo.signals[entry.Signal.ID]
	if signal.HitTPCount != 2 || signal.TotalPips != 120 || len(repo.hits[entry.Signal.ID]) != 2 {
		t.Fatalf("unexpected totals: count=%d pips=%v hits=%d", signal.HitTPCount, signal.TotalPips, len(repo.hits[entry.Signal.ID]))
	}
}

func TestIngestTPHitOutOfOrderKeepsHighestTPPips(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	entry, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "buy",
		Zone: "3595 - 3605", TakeProfit: "3615 - 3625 - 3635 - 3645",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}

	tp1, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "long", HitTP: "Profit : +50 PIPS", TPIndex: "1",
	})
	if err != nil || tp1.Action != "tp_hit_recorded" || tp1.Signal.TotalPips != 50 || tp1.Signal.HitTPCount != 1 {
		t.Fatalf("tp1: result=%+v err=%v", tp1, err)
	}

	// Jump from TP1 to TP3: TP2 omitted, pips follow TP3.
	tp3, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "long", HitTP: "Profit : +150 PIPS", TPIndex: "3",
	})
	if err != nil || tp3.Action != "tp_hit_recorded" || tp3.Signal.TotalPips != 150 || tp3.Signal.HitTPCount != 3 {
		t.Fatalf("tp3: result=%+v err=%v", tp3, err)
	}

	// Delayed TP2 arrives later: recorded as hit, but profit stays TP3 pips.
	tp2, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "long", HitTP: "Profit : +90 PIPS", TPIndex: "2",
	})
	if err != nil || tp2.Action != "tp_hit_recorded" || tp2.Hit.TPNumber != 2 {
		t.Fatalf("delayed tp2: result=%+v err=%v", tp2, err)
	}

	signal := repo.signals[entry.Signal.ID]
	if signal.HitTPCount != 3 || signal.TotalPips != 150 || len(repo.hits[entry.Signal.ID]) != 3 {
		t.Fatalf("unexpected totals: count=%d pips=%v hits=%d", signal.HitTPCount, signal.TotalPips, len(repo.hits[entry.Signal.ID]))
	}
}

func TestIngestFinalTPHitClosesSignalWithFullTPReason(t *testing.T) {
	repo := newMockSignalRepository()
	svc := NewSignalService(repo)

	entry, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "buy",
		Zone: "3595 - 3605", TakeProfit: "3615 - 3625 - 3635",
	})
	if err != nil {
		t.Fatalf("entry: %v", err)
	}

	tp1, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "long", HitTP: "Profit : +50 PIPS", TPIndex: "1",
	})
	if err != nil || tp1.Signal.Status != model.StatusActive {
		t.Fatalf("tp1 must stay active: result=%+v err=%v", tp1, err)
	}

	tp3, err := svc.Ingest(context.Background(), IngestInput{
		Symbol: "XAUSCALP", ChatID: "c1", Direction: "long", HitTP: "Profit : +150 PIPS", TPIndex: "3",
	})
	if err != nil {
		t.Fatalf("final tp: %v", err)
	}
	if tp3.Signal.Status != model.StatusClosed {
		t.Fatalf("expected closed after final TP, got %q", tp3.Signal.Status)
	}
	if tp3.Signal.CloseReason == nil || *tp3.Signal.CloseReason != "full_tp" {
		t.Fatalf("expected close_reason full_tp, got %v", tp3.Signal.CloseReason)
	}
	if tp3.Signal.ClosedAt == nil {
		t.Fatal("expected closed_at set")
	}
	if tp3.Signal.HitTPCount != 3 || tp3.Signal.TotalPips != 150 {
		t.Fatalf("unexpected totals: count=%d pips=%v", tp3.Signal.HitTPCount, tp3.Signal.TotalPips)
	}
	if repo.signals[entry.Signal.ID].Status != model.StatusClosed {
		t.Fatal("stored signal must be closed")
	}
}

func TestIngestTPHitInvalidTPIndex(t *testing.T) {
	for _, value := range []string{"abc", "0", "-1"} {
		svc := NewSignalService(newMockSignalRepository())
		_, err := svc.Ingest(context.Background(), IngestInput{
			Symbol: "XAUUSD", ChatID: "c1", Direction: "short", HitTP: "Profit : +10 PIPS", TPIndex: value,
		})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("tp_index %q: expected ErrInvalidInput, got %v", value, err)
		}
	}
}
