package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type mockStrategyRepository struct {
	strategies map[uuid.UUID]*model.Strategy
	owners     map[uuid.UUID]uuid.UUID
	createErr  error
	updateErr  error
	deleteErr  error
}

func newMockStrategyRepository() *mockStrategyRepository {
	return &mockStrategyRepository{
		strategies: make(map[uuid.UUID]*model.Strategy),
		owners:     make(map[uuid.UUID]uuid.UUID),
	}
}

func (r *mockStrategyRepository) Create(
	ctx context.Context,
	userID uuid.UUID,
	strategy *model.Strategy,
) error {
	if r.createErr != nil {
		return r.createErr
	}

	strategy.ID = uuid.New()
	copied := *strategy
	r.strategies[strategy.ID] = &copied
	r.owners[strategy.ID] = userID

	return nil
}

func (r *mockStrategyRepository) FindByID(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Strategy, error) {
	strategy, exists := r.strategies[id]
	if !exists || r.owners[id] != userID {
		return nil, nil
	}

	return strategy, nil
}

func (r *mockStrategyRepository) FindAllByAccountID(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) ([]*model.Strategy, error) {
	result := make([]*model.Strategy, 0)

	for id, strategy := range r.strategies {
		if r.owners[id] == userID && strategy.AccountID == accountID {
			result = append(result, strategy)
		}
	}

	return result, nil
}

func (r *mockStrategyRepository) Update(
	ctx context.Context,
	userID uuid.UUID,
	strategy *model.Strategy,
) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	if r.owners[strategy.ID] != userID {
		return pgx.ErrNoRows
	}

	copied := *strategy
	r.strategies[strategy.ID] = &copied

	return nil
}

func (r *mockStrategyRepository) FindEligibleBySymbol(ctx context.Context, symbol string) ([]*model.Strategy, error) {
	result := make([]*model.Strategy, 0)
	for _, st := range r.strategies {
		if strings.EqualFold(st.Symbol, symbol) {
			result = append(result, st)
		}
	}
	return result, nil
}

func (r *mockStrategyRepository) FindByIDUnscoped(ctx context.Context, id uuid.UUID) (*model.Strategy, error) {
	return r.strategies[id], nil
}

func (r *mockStrategyRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (bool, error) {
	if r.deleteErr != nil {
		return false, r.deleteErr
	}

	if r.owners[id] != userID {
		return false, nil
	}

	delete(r.strategies, id)
	delete(r.owners, id)

	return true, nil
}

func newTestStrategyService(
	userID uuid.UUID,
	accountID uuid.UUID,
	repo *mockStrategyRepository,
) *StrategyService {
	accountRepo := &mockAccountRepository{
		accounts: map[uuid.UUID]*model.Account{
			accountID: {
				ID:     accountID,
				UserID: userID,
			},
		},
	}

	return NewStrategyService(repo, accountRepo)
}

func strategyStringPtr(value string) *string {
	return &value
}

func strategyFloatPtr(value float64) *float64 {
	return &value
}

func validStrategyInput() StrategyInput {
	return StrategyInput{
		Symbol:       "XAUUSD",
		BrokerSymbol: "XAUUSDc",
		Enabled:      true,
		Lot:          0.01,
		TPMode:       strategyStringPtr("pips"),
		TPValue:      strategyFloatPtr(300),
		SLMode:       strategyStringPtr("percentage"),
		SLValue:      strategyFloatPtr(0.1),
	}
}

func validTrailingInput() StrategyInput {
	return StrategyInput{
		Symbol:          "XAUUSD",
		BrokerSymbol:    "XAUUSDc",
		Enabled:         true,
		Direction:       strategyStringPtr("both"),
		Lot:             0.1,
		ExitMode:        strategyStringPtr("trailing"),
		TrailMode:       strategyStringPtr("distance"),
		TrailUnit:       strategyStringPtr("pips"),
		TrailDistance:   strategyFloatPtr(50),
		TrailStep:       strategyFloatPtr(2),
		TrailActivation: strategyFloatPtr(100),
		TrailFloor:      strategyFloatPtr(50),
		OppositeClose:   true,
	}
}

func TestCreateStrategySuccess(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	strategy, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if strategy.AccountID != accountID {
		t.Fatalf("expected account %s, got %s", accountID, strategy.AccountID)
	}

	if strategy.ExitMode != model.ExitModeTPSL {
		t.Fatalf("expected default exit_mode tp_sl, got %q", strategy.ExitMode)
	}

	if strategy.Direction != model.DirectionBoth {
		t.Fatalf("expected default direction both, got %q", strategy.Direction)
	}

	if strategy.TPValue == nil || *strategy.TPValue != 300 {
		t.Fatalf("expected tp_value 300, got %v", strategy.TPValue)
	}

	otherUserID := uuid.New()
	_, err = svc.Get(context.Background(), otherUserID, strategy.ID)
	if !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound for other user, got %v", err)
	}
}

func TestCreateStrategyTrailingAndOppositeClose(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	strategy, err := svc.Create(context.Background(), userID, accountID, validTrailingInput())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !strategy.OppositeClose {
		t.Fatal("expected opposite_close true")
	}
	if strategy.ExitMode != model.ExitModeTrailing {
		t.Fatalf("expected exit_mode trailing, got %q", strategy.ExitMode)
	}
	if strategy.TPValue != nil || strategy.SLValue != nil || strategy.TPMode != nil || strategy.SLMode != nil {
		t.Fatalf("expected TP/SL cleared in trailing mode, got %+v", strategy)
	}
	if strategy.TrailMode == nil || *strategy.TrailMode != model.TrailModeDistance {
		t.Fatalf("expected trail_mode distance, got %v", strategy.TrailMode)
	}
	if strategy.TrailUnit == nil || *strategy.TrailUnit != model.TrailUnitPips {
		t.Fatalf("expected trail_unit pips, got %v", strategy.TrailUnit)
	}
	if strategy.TrailDistance == nil || *strategy.TrailDistance != 50 {
		t.Fatalf("expected trail_distance 50, got %v", strategy.TrailDistance)
	}
	if strategy.TrailStep == nil || *strategy.TrailStep != 2 {
		t.Fatalf("expected trail_step 2, got %v", strategy.TrailStep)
	}
	if strategy.TrailActivation == nil || *strategy.TrailActivation != 100 {
		t.Fatalf("expected trail_activation 100, got %v", strategy.TrailActivation)
	}
	if strategy.TrailFloor == nil || *strategy.TrailFloor != 50 {
		t.Fatalf("expected trail_floor 50, got %v", strategy.TrailFloor)
	}
}

func TestCreateStrategyTrailingStepAndBEP(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*StrategyInput)
		check  func(*testing.T, *model.Strategy)
	}{
		{
			name: "step mode defaults activation and floor",
			mutate: func(in *StrategyInput) {
				in.TrailMode = strategyStringPtr("step")
				in.TrailDistance = nil
				in.TrailStep = strategyFloatPtr(5)
				in.TrailActivation = nil
				in.TrailFloor = nil
			},
			check: func(t *testing.T, strategy *model.Strategy) {
				if strategy.TrailMode == nil || *strategy.TrailMode != model.TrailModeStep {
					t.Fatalf("expected step mode, got %v", strategy.TrailMode)
				}
				if strategy.TrailDistance != nil {
					t.Fatalf("expected trail_distance nil in step mode, got %v", strategy.TrailDistance)
				}
				if strategy.TrailStep == nil || *strategy.TrailStep != 5 {
					t.Fatalf("expected trail_step 5, got %v", strategy.TrailStep)
				}
				if strategy.TrailActivation == nil || *strategy.TrailActivation != 0 {
					t.Fatalf("expected trail_activation 0, got %v", strategy.TrailActivation)
				}
				if strategy.TrailFloor == nil || *strategy.TrailFloor != 0 {
					t.Fatalf("expected trail_floor 0, got %v", strategy.TrailFloor)
				}
			},
		},
		{
			name: "bep mode defaults offset",
			mutate: func(in *StrategyInput) {
				in.TrailMode = strategyStringPtr("bep")
				in.TrailDistance = nil
				in.TrailStep = nil
				in.TrailActivation = nil
				in.TrailFloor = nil
				in.TrailBETarget = strategyFloatPtr(50)
				in.TrailBEOffset = nil
			},
			check: func(t *testing.T, strategy *model.Strategy) {
				if strategy.TrailMode == nil || *strategy.TrailMode != model.TrailModeBEP {
					t.Fatalf("expected bep mode, got %v", strategy.TrailMode)
				}
				if strategy.TrailBETarget == nil || *strategy.TrailBETarget != 50 {
					t.Fatalf("expected trail_be_target 50, got %v", strategy.TrailBETarget)
				}
				if strategy.TrailBEOffset == nil || *strategy.TrailBEOffset != 0 {
					t.Fatalf("expected trail_be_offset 0, got %v", strategy.TrailBEOffset)
				}
				if strategy.TrailDistance != nil || strategy.TrailStep != nil {
					t.Fatalf("expected distance/step cleared in bep mode, got %+v", strategy)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			userID := uuid.New()
			accountID := uuid.New()
			repo := newMockStrategyRepository()
			svc := newTestStrategyService(userID, accountID, repo)

			input := validTrailingInput()
			test.mutate(&input)

			strategy, err := svc.Create(context.Background(), userID, accountID, input)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			test.check(t, strategy)
		})
	}
}

func TestCreateStrategyValidationErrors(t *testing.T) {
	tpSLTests := []struct {
		name   string
		mutate func(*StrategyInput)
		want   error
	}{
		{name: "missing symbol", mutate: func(in *StrategyInput) { in.Symbol = "  " }, want: ErrStrategySymbolRequired},
		{name: "symbol too long", mutate: func(in *StrategyInput) { in.Symbol = "AAAAAAAAAAAAAAAAAAAAA" }, want: ErrStrategySymbolTooLong},
		{name: "symbol has spaces", mutate: func(in *StrategyInput) { in.Symbol = "XAU USD" }, want: ErrStrategySymbolHasSpaces},
		{name: "missing broker symbol", mutate: func(in *StrategyInput) { in.BrokerSymbol = "" }, want: ErrBrokerSymbolRequired},
		{name: "broker symbol too long", mutate: func(in *StrategyInput) {
			in.BrokerSymbol = string(make([]rune, 51))
		}, want: ErrBrokerSymbolTooLong},
		{name: "broker symbol has spaces", mutate: func(in *StrategyInput) { in.BrokerSymbol = "XAU USDc" }, want: ErrBrokerSymbolHasSpaces},
		{name: "lot invalid", mutate: func(in *StrategyInput) { in.Lot = 0 }, want: ErrStrategyLotInvalid},
		{name: "direction invalid", mutate: func(in *StrategyInput) { in.Direction = strategyStringPtr("up") }, want: ErrStrategyDirectionInvalid},
		{name: "tp mode invalid", mutate: func(in *StrategyInput) { in.TPMode = strategyStringPtr("points") }, want: ErrStrategyTPModeInvalid},
		{name: "tp value missing", mutate: func(in *StrategyInput) { in.TPValue = nil }, want: ErrStrategyTPValueRequired},
		{name: "tp value unexpected", mutate: func(in *StrategyInput) { in.TPMode = nil }, want: ErrStrategyTPValueUnexpected},
		{name: "tp value invalid", mutate: func(in *StrategyInput) { in.TPValue = strategyFloatPtr(0) }, want: ErrStrategyTPValueInvalid},
		{name: "tp index invalid", mutate: func(in *StrategyInput) {
			in.TPMode = strategyStringPtr("index_tp")
			in.TPValue = strategyFloatPtr(1.5)
		}, want: ErrStrategyTPIndexInvalid},
		{name: "sl mode invalid", mutate: func(in *StrategyInput) { in.SLMode = strategyStringPtr("index_tp") }, want: ErrStrategySLModeInvalid},
		{name: "sl value missing", mutate: func(in *StrategyInput) { in.SLValue = nil }, want: ErrStrategySLValueRequired},
		{name: "sl value unexpected", mutate: func(in *StrategyInput) { in.SLMode = nil }, want: ErrStrategySLValueUnexpected},
		{name: "sl value invalid", mutate: func(in *StrategyInput) { in.SLValue = strategyFloatPtr(-1) }, want: ErrStrategySLValueInvalid},
	}

	for _, test := range tpSLTests {
		t.Run(test.name, func(t *testing.T) {
			userID := uuid.New()
			accountID := uuid.New()
			svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

			input := validStrategyInput()
			test.mutate(&input)

			_, err := svc.Create(context.Background(), userID, accountID, input)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}

	trailingTests := []struct {
		name   string
		mutate func(*StrategyInput)
		want   error
	}{
		{name: "exit mode invalid", mutate: func(in *StrategyInput) { in.ExitMode = strategyStringPtr("scale_out") }, want: ErrStrategyExitModeInvalid},
		{name: "trail mode invalid", mutate: func(in *StrategyInput) { in.TrailMode = strategyStringPtr("foo") }, want: ErrStrategyTrailModeInvalid},
		{name: "trail unit invalid", mutate: func(in *StrategyInput) { in.TrailUnit = strategyStringPtr("lots") }, want: ErrStrategyTrailUnitInvalid},
		{name: "distance missing", mutate: func(in *StrategyInput) { in.TrailDistance = nil }, want: ErrStrategyTrailDistanceRequired},
		{name: "distance zero", mutate: func(in *StrategyInput) { in.TrailDistance = strategyFloatPtr(0) }, want: ErrStrategyTrailDistanceInvalid},
		{name: "step missing", mutate: func(in *StrategyInput) {
			in.TrailMode = strategyStringPtr("step")
			in.TrailStep = nil
		}, want: ErrStrategyTrailStepRequired},
		{name: "step zero", mutate: func(in *StrategyInput) {
			in.TrailMode = strategyStringPtr("step")
			in.TrailStep = strategyFloatPtr(0)
		}, want: ErrStrategyTrailStepInvalid},
		{name: "bep target missing", mutate: func(in *StrategyInput) {
			in.TrailMode = strategyStringPtr("bep")
			in.TrailBETarget = nil
		}, want: ErrStrategyTrailBETargetRequired},
		{name: "bep target zero", mutate: func(in *StrategyInput) {
			in.TrailMode = strategyStringPtr("bep")
			in.TrailBETarget = strategyFloatPtr(0)
		}, want: ErrStrategyTrailBETargetInvalid},
		{name: "negative activation", mutate: func(in *StrategyInput) { in.TrailActivation = strategyFloatPtr(-1) }, want: ErrStrategyTrailValueInvalid},
	}

	for _, test := range trailingTests {
		t.Run(test.name, func(t *testing.T) {
			userID := uuid.New()
			accountID := uuid.New()
			svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

			input := validTrailingInput()
			test.mutate(&input)

			_, err := svc.Create(context.Background(), userID, accountID, input)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func TestCreateStrategyAccountNotFound(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

	_, err := svc.Create(context.Background(), uuid.New(), accountID, validStrategyInput())
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestCreateStrategyDuplicateSymbol(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	repo.createErr = &pgconn.PgError{
		Code:           "23505",
		ConstraintName: "symbol_strategies_account_symbol_unique",
	}
	svc := newTestStrategyService(userID, accountID, repo)

	_, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if !errors.Is(err, ErrStrategyAlreadyExists) {
		t.Fatalf("expected ErrStrategyAlreadyExists, got %v", err)
	}
}

func TestUpdateStrategySuccess(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	created, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	updated, err := svc.Update(context.Background(), userID, created.ID, StrategyInput{
		Symbol:        "NQ100",
		BrokerSymbol:  "NQ100",
		Enabled:       true,
		Direction:     strategyStringPtr("short"),
		Lot:           0.1,
		OppositeClose: true,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if updated.Symbol != "NQ100" || updated.Direction != model.DirectionShort || !updated.OppositeClose {
		t.Fatalf("unexpected updated strategy: %+v", updated)
	}
	if updated.AccountID != accountID {
		t.Fatalf("expected account %s, got %s", accountID, updated.AccountID)
	}
}

func TestUpdateStrategyNotFound(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

	_, err := svc.Update(context.Background(), userID, uuid.New(), StrategyInput{
		Symbol: "XAUUSD", BrokerSymbol: "XAUUSDc", Lot: 0.01,
	})
	if !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound, got %v", err)
	}
}

func TestListStrategiesOwnedOnly(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	if _, err := svc.Create(context.Background(), userID, accountID, validStrategyInput()); err != nil {
		t.Fatalf("create: %v", err)
	}

	list, err := svc.List(context.Background(), userID, accountID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 strategy, got %d", len(list))
	}

	otherList, err := svc.List(context.Background(), uuid.New(), accountID)
	if err != nil {
		t.Fatalf("list other: %v", err)
	}
	if len(otherList) != 0 {
		t.Fatalf("expected 0 strategies for other user, got %d", len(otherList))
	}
}

func TestDeleteStrategy(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	created, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := svc.Delete(context.Background(), userID, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if err := svc.Delete(context.Background(), userID, created.ID); !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound, got %v", err)
	}
}
