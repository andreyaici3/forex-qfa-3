package service

import (
	"context"
	"errors"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type mockStrategyRepository struct {
	strategies      map[uuid.UUID]*model.Strategy
	owners          map[uuid.UUID]uuid.UUID
	createErr       error
	updateErr       error
	addSymbolErr    error
	deleteSymbolErr error
	deleteErr       error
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
	for i := range strategy.Symbols {
		strategy.Symbols[i].ID = uuid.New()
		strategy.Symbols[i].StrategyID = strategy.ID
	}

	r.strategies[strategy.ID] = strategy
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

	for i := range strategy.Symbols {
		strategy.Symbols[i].ID = uuid.New()
		strategy.Symbols[i].StrategyID = strategy.ID
	}

	r.strategies[strategy.ID] = strategy

	return nil
}

func (r *mockStrategyRepository) AddSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	symbol *model.StrategySymbol,
) error {
	if r.addSymbolErr != nil {
		return r.addSymbolErr
	}

	strategy, exists := r.strategies[strategyID]
	if !exists || r.owners[strategyID] != userID {
		return pgx.ErrNoRows
	}

	symbol.ID = uuid.New()
	symbol.StrategyID = strategyID
	strategy.Symbols = append(strategy.Symbols, *symbol)

	return nil
}

func (r *mockStrategyRepository) DeleteSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	symbolID uuid.UUID,
) (bool, error) {
	if r.deleteSymbolErr != nil {
		return false, r.deleteSymbolErr
	}

	strategy, exists := r.strategies[strategyID]
	if !exists || r.owners[strategyID] != userID {
		return false, nil
	}

	for i := range strategy.Symbols {
		if strategy.Symbols[i].ID == symbolID {
			strategy.Symbols = append(strategy.Symbols[:i], strategy.Symbols[i+1:]...)
			return true, nil
		}
	}

	return false, nil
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

func validStrategyInput() CreateStrategyInput {
	return CreateStrategyInput{
		Name: "Scalper Strategy",
		Symbols: []StrategySymbolInput{
			{
				Symbol:       "XAUUSD",
				BrokerSymbol: "XAUUSDc",
				Enabled:      true,
				Lot:          0.01,
				TPMode:       strategyStringPtr("pips"),
				TPValue:      strategyFloatPtr(300),
				SLMode:       strategyStringPtr("percentage"),
				SLValue:      strategyFloatPtr(0.1),
			},
		},
	}
}

func TestCreateStrategySuccess(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	input := validStrategyInput()
	input.Description = strategyStringPtr("  My description  ")
	input.Symbols = append(input.Symbols, StrategySymbolInput{
		Symbol:       "NAS100",
		BrokerSymbol: "NAS100",
		Enabled:      false,
		Direction:    strategyStringPtr("long"),
		Lot:          0.05,
		TPMode:       strategyStringPtr("index_tp"),
		TPValue:      strategyFloatPtr(2),
	})

	strategy, err := svc.Create(context.Background(), userID, accountID, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if strategy.AccountID != accountID {
		t.Fatalf("expected account %s, got %s", accountID, strategy.AccountID)
	}

	if strategy.Description == nil || *strategy.Description != "My description" {
		t.Fatalf("expected trimmed description, got %v", strategy.Description)
	}

	if len(strategy.Symbols) != 2 {
		t.Fatalf("expected 2 symbols, got %d", len(strategy.Symbols))
	}

	if strategy.Symbols[0].Direction != model.DirectionBoth {
		t.Fatalf("expected default direction both, got %q", strategy.Symbols[0].Direction)
	}

	if strategy.Symbols[1].Direction != model.DirectionLong {
		t.Fatalf("expected direction long, got %q", strategy.Symbols[1].Direction)
	}

	// ownership: another user must not see the strategy
	otherUserID := uuid.New()
	_, err = svc.Get(context.Background(), otherUserID, strategy.ID)
	if !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound for other user, got %v", err)
	}
}

func TestCreateStrategyValidationErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CreateStrategyInput)
		want   error
	}{
		{name: "missing name", mutate: func(in *CreateStrategyInput) { in.Name = "  " }, want: ErrStrategyNameRequired},
		{name: "name too long", mutate: func(in *CreateStrategyInput) { in.Name = string(make([]rune, 101)) }, want: ErrStrategyNameTooLong},
		{name: "missing symbols", mutate: func(in *CreateStrategyInput) { in.Symbols = nil }, want: ErrStrategySymbolsRequired},
		{name: "missing symbol", mutate: func(in *CreateStrategyInput) { in.Symbols[0].Symbol = "  " }, want: ErrStrategySymbolRequired},
		{name: "symbol too long", mutate: func(in *CreateStrategyInput) { in.Symbols[0].Symbol = "AAAAAAAAAAAAAAAAAAAAA" }, want: ErrStrategySymbolTooLong},
		{name: "symbol has spaces", mutate: func(in *CreateStrategyInput) { in.Symbols[0].Symbol = "XAU USD" }, want: ErrStrategySymbolHasSpaces},
		{name: "duplicate symbol", mutate: func(in *CreateStrategyInput) {
			dup := in.Symbols[0]
			in.Symbols = append(in.Symbols, dup)
		}, want: ErrStrategySymbolDuplicate},
		{name: "missing broker symbol", mutate: func(in *CreateStrategyInput) { in.Symbols[0].BrokerSymbol = "" }, want: ErrBrokerSymbolRequired},
		{name: "broker symbol too long", mutate: func(in *CreateStrategyInput) {
			in.Symbols[0].BrokerSymbol = string(make([]rune, 51))
		}, want: ErrBrokerSymbolTooLong},
		{name: "broker symbol has spaces", mutate: func(in *CreateStrategyInput) { in.Symbols[0].BrokerSymbol = "XAU USDc" }, want: ErrBrokerSymbolHasSpaces},
		{name: "lot invalid", mutate: func(in *CreateStrategyInput) { in.Symbols[0].Lot = 0 }, want: ErrStrategyLotInvalid},
		{name: "direction invalid", mutate: func(in *CreateStrategyInput) { in.Symbols[0].Direction = strategyStringPtr("up") }, want: ErrStrategyDirectionInvalid},
		{name: "tp mode invalid", mutate: func(in *CreateStrategyInput) { in.Symbols[0].TPMode = strategyStringPtr("points") }, want: ErrStrategyTPModeInvalid},
		{name: "tp value missing", mutate: func(in *CreateStrategyInput) { in.Symbols[0].TPValue = nil }, want: ErrStrategyTPValueRequired},
		{name: "tp value unexpected", mutate: func(in *CreateStrategyInput) { in.Symbols[0].TPMode = nil }, want: ErrStrategyTPValueUnexpected},
		{name: "tp value invalid", mutate: func(in *CreateStrategyInput) { in.Symbols[0].TPValue = strategyFloatPtr(0) }, want: ErrStrategyTPValueInvalid},
		{name: "tp index invalid", mutate: func(in *CreateStrategyInput) {
			in.Symbols[0].TPMode = strategyStringPtr("index_tp")
			in.Symbols[0].TPValue = strategyFloatPtr(1.5)
		}, want: ErrStrategyTPIndexInvalid},
		{name: "tp index zero", mutate: func(in *CreateStrategyInput) {
			in.Symbols[0].TPMode = strategyStringPtr("index_tp")
			in.Symbols[0].TPValue = strategyFloatPtr(0)
		}, want: ErrStrategyTPIndexInvalid},
		{name: "sl mode invalid", mutate: func(in *CreateStrategyInput) { in.Symbols[0].SLMode = strategyStringPtr("index_tp") }, want: ErrStrategySLModeInvalid},
		{name: "sl value missing", mutate: func(in *CreateStrategyInput) { in.Symbols[0].SLValue = nil }, want: ErrStrategySLValueRequired},
		{name: "sl value unexpected", mutate: func(in *CreateStrategyInput) { in.Symbols[0].SLMode = nil }, want: ErrStrategySLValueUnexpected},
		{name: "sl value invalid", mutate: func(in *CreateStrategyInput) { in.Symbols[0].SLValue = strategyFloatPtr(-1) }, want: ErrStrategySLValueInvalid},
	}

	for _, test := range tests {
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

func TestUpdateStrategySuccess(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	created, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	updated, err := svc.Update(context.Background(), userID, created.ID, UpdateStrategyInput{
		Name: "Renamed",
		Symbols: []StrategySymbolInput{
			{
				Symbol:       "NQ100",
				BrokerSymbol: "NQ100",
				Enabled:      true,
				Direction:    strategyStringPtr("short"),
				Lot:          0.1,
			},
		},
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if updated.Name != "Renamed" || len(updated.Symbols) != 1 {
		t.Fatalf("unexpected updated strategy: %+v", updated)
	}

	if updated.Symbols[0].Direction != model.DirectionShort {
		t.Fatalf("expected short direction, got %q", updated.Symbols[0].Direction)
	}
}

func TestUpdateStrategyNotFound(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

	_, err := svc.Update(context.Background(), userID, uuid.New(), UpdateStrategyInput{
		Name: "Renamed",
		Symbols: []StrategySymbolInput{
			{Symbol: "XAUUSD", BrokerSymbol: "XAUUSDc", Lot: 0.01},
		},
	})
	if !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound, got %v", err)
	}
}

func TestAddSymbolSuccessAndDuplicate(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	created, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	added, err := svc.AddSymbol(context.Background(), userID, created.ID, StrategySymbolInput{
		Symbol:       "NASDAQ",
		BrokerSymbol: "NAS100",
		Enabled:      true,
		Direction:    strategyStringPtr("short"),
		Lot:          0.05,
	})
	if err != nil {
		t.Fatalf("add symbol: %v", err)
	}

	if added.ID == uuid.Nil || added.StrategyID != created.ID {
		t.Fatalf("expected symbol ID and strategy ID set, got %+v", added)
	}

	if added.Direction != model.DirectionShort {
		t.Fatalf("expected short direction, got %q", added.Direction)
	}
}

func TestAddSymbolDuplicate(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	created, err := svc.Create(context.Background(), userID, accountID, validStrategyInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err = svc.AddSymbol(context.Background(), userID, created.ID, StrategySymbolInput{
		Symbol:       "XAUUSD",
		BrokerSymbol: "XAUUSDc",
		Lot:          0.01,
	})
	if !errors.Is(err, ErrStrategySymbolAlreadyExists) {
		t.Fatalf("expected ErrStrategySymbolAlreadyExists, got %v", err)
	}
}

func TestAddSymbolStrategyNotFound(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

	_, err := svc.AddSymbol(context.Background(), userID, uuid.New(), StrategySymbolInput{
		Symbol:       "XAUUSD",
		BrokerSymbol: "XAUUSDc",
		Lot:          0.01,
	})
	if !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound, got %v", err)
	}
}

func TestDeleteSymbol(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	repo := newMockStrategyRepository()
	svc := newTestStrategyService(userID, accountID, repo)

	input := validStrategyInput()
	input.Symbols = append(input.Symbols, StrategySymbolInput{
		Symbol:       "NASDAQ",
		BrokerSymbol: "NAS100",
		Enabled:      true,
		Lot:          0.05,
	})

	created, err := svc.Create(context.Background(), userID, accountID, input)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := svc.DeleteSymbol(context.Background(), userID, created.ID, created.Symbols[1].ID); err != nil {
		t.Fatalf("delete symbol: %v", err)
	}

	after, err := svc.Get(context.Background(), userID, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if len(after.Symbols) != 1 {
		t.Fatalf("expected 1 symbol left, got %d", len(after.Symbols))
	}

	err = svc.DeleteSymbol(context.Background(), userID, created.ID, created.Symbols[0].ID)
	if !errors.Is(err, ErrStrategyLastSymbol) {
		t.Fatalf("expected ErrStrategyLastSymbol, got %v", err)
	}

	err = svc.DeleteSymbol(context.Background(), userID, created.ID, uuid.New())
	if !errors.Is(err, ErrStrategySymbolNotFound) {
		t.Fatalf("expected ErrStrategySymbolNotFound, got %v", err)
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

func TestDeleteStrategyNotFound(t *testing.T) {
	userID := uuid.New()
	accountID := uuid.New()
	svc := newTestStrategyService(userID, accountID, newMockStrategyRepository())

	if err := svc.Delete(context.Background(), userID, uuid.New()); !errors.Is(err, ErrStrategyNotFound) {
		t.Fatalf("expected ErrStrategyNotFound, got %v", err)
	}
}
