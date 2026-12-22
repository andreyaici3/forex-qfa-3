package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrStrategyNotFound            = errors.New("metatrader strategy not found")
	ErrStrategySymbolAlreadyExists = errors.New("strategy symbol already exists")
	ErrStrategySymbolNotFound      = errors.New("strategy symbol not found")
	ErrStrategyLastSymbol          = errors.New("strategy must have at least one symbol")

	ErrStrategyNameRequired      = errors.New("strategy name is required")
	ErrStrategyNameTooLong       = errors.New("strategy name must not exceed 100 characters")
	ErrStrategySymbolsRequired   = errors.New("at least one strategy symbol is required")
	ErrStrategySymbolRequired    = errors.New("symbol is required")
	ErrStrategySymbolTooLong     = errors.New("symbol must not exceed 20 characters")
	ErrStrategySymbolHasSpaces   = errors.New("symbol must not contain spaces")
	ErrStrategySymbolDuplicate   = errors.New("strategy symbols must be unique")
	ErrBrokerSymbolRequired      = errors.New("broker_symbol is required")
	ErrBrokerSymbolTooLong       = errors.New("broker_symbol must not exceed 50 characters")
	ErrBrokerSymbolHasSpaces     = errors.New("broker_symbol must not contain spaces")
	ErrStrategyLotInvalid        = errors.New("lot must be greater than zero")
	ErrStrategyDirectionInvalid  = errors.New("direction must be either long, short, or both")
	ErrStrategyTPModeInvalid     = errors.New("tp_mode must be either pips, percentage, or index_tp")
	ErrStrategyTPValueRequired   = errors.New("tp_value is required when tp_mode is set")
	ErrStrategyTPValueUnexpected = errors.New("tp_value must be empty when tp_mode is empty")
	ErrStrategyTPValueInvalid    = errors.New("tp_value must be greater than zero")
	ErrStrategyTPIndexInvalid    = errors.New("index_tp value must be an integer greater than or equal to 1")
	ErrStrategySLModeInvalid     = errors.New("sl_mode must be either pips or percentage")
	ErrStrategySLValueRequired   = errors.New("sl_value is required when sl_mode is set")
	ErrStrategySLValueUnexpected = errors.New("sl_value must be empty when sl_mode is empty")
	ErrStrategySLValueInvalid    = errors.New("sl_value must be greater than zero")
)

type StrategyService struct {
	strategyRepository repository.StrategyRepository
	accountRepository  repository.AccountRepository
}

func NewStrategyService(
	strategyRepository repository.StrategyRepository,
	accountRepository repository.AccountRepository,
) *StrategyService {
	return &StrategyService{
		strategyRepository: strategyRepository,
		accountRepository:  accountRepository,
	}
}

type StrategySymbolInput struct {
	Symbol       string
	BrokerSymbol string
	Enabled      bool
	Direction    *string
	Lot          float64
	TPMode       *string
	TPValue      *float64
	SLMode       *string
	SLValue      *float64
}

type CreateStrategyInput struct {
	Name        string
	Description *string
	Symbols     []StrategySymbolInput
}

type UpdateStrategyInput struct {
	Name        string
	Description *string
	Symbols     []StrategySymbolInput
}

func (s *StrategyService) Create(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
	input CreateStrategyInput,
) (*model.Strategy, error) {
	account, err := s.accountRepository.FindByID(ctx, userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("find metatrader account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	strategy, err := buildStrategy(input.Name, input.Description, input.Symbols)
	if err != nil {
		return nil, err
	}

	strategy.AccountID = accountID

	if err := s.strategyRepository.Create(ctx, userID, strategy); err != nil {
		return nil, fmt.Errorf("create metatrader strategy: %w", err)
	}

	return strategy, nil
}

func (s *StrategyService) List(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) ([]*model.Strategy, error) {
	strategies, err := s.strategyRepository.FindAllByAccountID(ctx, userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("list metatrader strategies: %w", err)
	}

	return strategies, nil
}

func (s *StrategyService) Get(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Strategy, error) {
	strategy, err := s.strategyRepository.FindByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("get metatrader strategy: %w", err)
	}

	if strategy == nil {
		return nil, ErrStrategyNotFound
	}

	return strategy, nil
}

func (s *StrategyService) Update(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
	input UpdateStrategyInput,
) (*model.Strategy, error) {
	strategy, err := s.strategyRepository.FindByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("find metatrader strategy: %w", err)
	}

	if strategy == nil {
		return nil, ErrStrategyNotFound
	}

	account, err := s.accountRepository.FindByID(ctx, userID, strategy.AccountID)
	if err != nil {
		return nil, fmt.Errorf("find metatrader account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	built, err := buildStrategy(input.Name, input.Description, input.Symbols)
	if err != nil {
		return nil, err
	}

	strategy.Name = built.Name
	strategy.Description = built.Description
	strategy.Symbols = built.Symbols

	if err := s.strategyRepository.Update(ctx, userID, strategy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStrategyNotFound
		}

		return nil, fmt.Errorf("update metatrader strategy: %w", err)
	}

	return strategy, nil
}

func (s *StrategyService) AddSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	input StrategySymbolInput,
) (*model.StrategySymbol, error) {
	strategy, err := s.strategyRepository.FindByID(ctx, userID, strategyID)
	if err != nil {
		return nil, fmt.Errorf("find metatrader strategy: %w", err)
	}

	if strategy == nil {
		return nil, ErrStrategyNotFound
	}

	symbol, err := buildStrategySymbol(input, make(map[string]struct{}))
	if err != nil {
		return nil, err
	}

	for i := range strategy.Symbols {
		if strategy.Symbols[i].Symbol == symbol.Symbol {
			return nil, ErrStrategySymbolAlreadyExists
		}
	}

	symbol.StrategyID = strategyID

	if err := s.strategyRepository.AddSymbol(ctx, userID, strategyID, &symbol); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStrategyNotFound
		}

		if isDuplicateStrategySymbol(err) {
			return nil, ErrStrategySymbolAlreadyExists
		}

		return nil, fmt.Errorf("add metatrader strategy symbol: %w", err)
	}

	return &symbol, nil
}

func (s *StrategyService) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) error {
	deleted, err := s.strategyRepository.Delete(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("delete metatrader strategy: %w", err)
	}

	if !deleted {
		return ErrStrategyNotFound
	}

	return nil
}

func (s *StrategyService) DeleteSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	symbolID uuid.UUID,
) error {
	strategy, err := s.strategyRepository.FindByID(ctx, userID, strategyID)
	if err != nil {
		return fmt.Errorf("find metatrader strategy: %w", err)
	}

	if strategy == nil {
		return ErrStrategyNotFound
	}

	found := false
	for i := range strategy.Symbols {
		if strategy.Symbols[i].ID == symbolID {
			found = true
			break
		}
	}

	if !found {
		return ErrStrategySymbolNotFound
	}

	if len(strategy.Symbols) <= 1 {
		return ErrStrategyLastSymbol
	}

	deleted, err := s.strategyRepository.DeleteSymbol(ctx, userID, strategyID, symbolID)
	if err != nil {
		return fmt.Errorf("delete metatrader strategy symbol: %w", err)
	}

	if !deleted {
		return ErrStrategySymbolNotFound
	}

	return nil
}

func buildStrategy(
	name string,
	description *string,
	symbolsInput []StrategySymbolInput,
) (*model.Strategy, error) {
	trimmedName := strings.TrimSpace(name)

	if trimmedName == "" {
		return nil, ErrStrategyNameRequired
	}

	if utf8.RuneCountInString(trimmedName) > 100 {
		return nil, ErrStrategyNameTooLong
	}

	var trimmedDescription *string
	if description != nil {
		d := strings.TrimSpace(*description)
		if d != "" {
			trimmedDescription = &d
		}
	}

	if len(symbolsInput) == 0 {
		return nil, ErrStrategySymbolsRequired
	}

	seenSymbols := make(map[string]struct{}, len(symbolsInput))
	symbols := make([]model.StrategySymbol, 0, len(symbolsInput))

	for i := range symbolsInput {
		symbol, err := buildStrategySymbol(symbolsInput[i], seenSymbols)
		if err != nil {
			return nil, err
		}

		seenSymbols[symbol.Symbol] = struct{}{}
		symbols = append(symbols, symbol)
	}

	return &model.Strategy{
		Name:        trimmedName,
		Description: trimmedDescription,
		Symbols:     symbols,
	}, nil
}

func buildStrategySymbol(
	input StrategySymbolInput,
	seenSymbols map[string]struct{},
) (model.StrategySymbol, error) {
	symbolName := strings.TrimSpace(input.Symbol)

	if symbolName == "" {
		return model.StrategySymbol{}, ErrStrategySymbolRequired
	}

	if utf8.RuneCountInString(symbolName) > 20 {
		return model.StrategySymbol{}, ErrStrategySymbolTooLong
	}

	if strings.Contains(symbolName, " ") {
		return model.StrategySymbol{}, ErrStrategySymbolHasSpaces
	}

	if _, exists := seenSymbols[symbolName]; exists {
		return model.StrategySymbol{}, ErrStrategySymbolDuplicate
	}

	brokerSymbol := strings.TrimSpace(input.BrokerSymbol)

	if brokerSymbol == "" {
		return model.StrategySymbol{}, ErrBrokerSymbolRequired
	}

	if utf8.RuneCountInString(brokerSymbol) > 50 {
		return model.StrategySymbol{}, ErrBrokerSymbolTooLong
	}

	if strings.Contains(brokerSymbol, " ") {
		return model.StrategySymbol{}, ErrBrokerSymbolHasSpaces
	}

	if input.Lot <= 0 {
		return model.StrategySymbol{}, ErrStrategyLotInvalid
	}

	direction, err := validateDirection(input.Direction)
	if err != nil {
		return model.StrategySymbol{}, err
	}

	tpMode, err := validateTP(input.TPMode, input.TPValue)
	if err != nil {
		return model.StrategySymbol{}, err
	}

	slMode, err := validateSL(input.SLMode, input.SLValue)
	if err != nil {
		return model.StrategySymbol{}, err
	}

	return model.StrategySymbol{
		Symbol:       symbolName,
		BrokerSymbol: brokerSymbol,
		Enabled:      input.Enabled,
		Direction:    direction,
		Lot:          input.Lot,
		TPMode:       tpMode,
		TPValue:      input.TPValue,
		SLMode:       slMode,
		SLValue:      input.SLValue,
	}, nil
}

func validateDirection(direction *string) (model.Direction, error) {
	if direction == nil {
		return model.DirectionBoth, nil
	}

	trimmed := strings.TrimSpace(*direction)
	if trimmed == "" {
		return model.DirectionBoth, nil
	}

	parsed := model.Direction(trimmed)

	switch parsed {
	case model.DirectionLong, model.DirectionShort, model.DirectionBoth:
		return parsed, nil
	default:
		return "", ErrStrategyDirectionInvalid
	}
}

func validateTP(mode *string, value *float64) (*model.TPMode, error) {
	if mode == nil {
		if value != nil {
			return nil, ErrStrategyTPValueUnexpected
		}

		return nil, nil
	}

	if value == nil {
		return nil, ErrStrategyTPValueRequired
	}

	parsedMode := model.TPMode(*mode)

	switch parsedMode {
	case model.TPModePips, model.TPModePercentage:
		if *value <= 0 {
			return nil, ErrStrategyTPValueInvalid
		}
	case model.TPModeIndex:
		if *value < 1 || *value != math.Trunc(*value) {
			return nil, ErrStrategyTPIndexInvalid
		}
	default:
		return nil, ErrStrategyTPModeInvalid
	}

	return &parsedMode, nil
}

func isDuplicateStrategySymbol(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolationCode &&
		pgErr.ConstraintName == "strategy_symbols_strategy_symbol_unique"
}

func validateSL(mode *string, value *float64) (*model.SLMode, error) {
	if mode == nil {
		if value != nil {
			return nil, ErrStrategySLValueUnexpected
		}

		return nil, nil
	}

	if value == nil {
		return nil, ErrStrategySLValueRequired
	}

	parsedMode := model.SLMode(*mode)

	switch parsedMode {
	case model.SLModePips, model.SLModePercentage:
		if *value <= 0 {
			return nil, ErrStrategySLValueInvalid
		}
	default:
		return nil, ErrStrategySLModeInvalid
	}

	return &parsedMode, nil
}
