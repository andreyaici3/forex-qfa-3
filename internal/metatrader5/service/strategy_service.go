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
	ErrStrategyNotFound      = errors.New("metatrader strategy not found")
	ErrStrategyAlreadyExists = errors.New("strategy for this symbol already exists")

	ErrStrategySymbolRequired    = errors.New("symbol is required")
	ErrStrategySymbolTooLong     = errors.New("symbol must not exceed 20 characters")
	ErrStrategySymbolHasSpaces   = errors.New("symbol must not contain spaces")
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

	ErrStrategyExitModeInvalid       = errors.New("exit_mode must be either tp_sl or trailing")
	ErrStrategyTrailModeInvalid      = errors.New("trail_mode must be either distance, step, or bep")
	ErrStrategyTrailUnitInvalid      = errors.New("trail_unit must be either points or pips")
	ErrStrategyTrailDistanceRequired = errors.New("trail_distance is required when trail_mode is distance")
	ErrStrategyTrailDistanceInvalid  = errors.New("trail_distance must be greater than zero")
	ErrStrategyTrailStepRequired     = errors.New("trail_step is required when trail_mode is step")
	ErrStrategyTrailStepInvalid      = errors.New("trail_step must be greater than zero")
	ErrStrategyTrailBETargetRequired = errors.New("trail_be_target is required when trail_mode is bep")
	ErrStrategyTrailBETargetInvalid  = errors.New("trail_be_target must be greater than zero")
	ErrStrategyTrailValueInvalid     = errors.New("trailing values must be greater than or equal to zero")

	ErrStrategyEntryModeInvalid         = errors.New("entry_mode must be either market or pending")
	ErrStrategyEntryPriceRefRequired    = errors.New("entry_price_ref is required when entry_mode is pending")
	ErrStrategyEntryPriceRefInvalid     = errors.New("entry_price_ref must be one of zone_low, zone_high, or zone_mid")
	ErrStrategyMaxSlippagePointsInvalid = errors.New("max_slippage_points must be between 0 and 10000")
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

// StrategyInput is the per-symbol strategy configuration. One MT5 account
// stores one strategy row per symbol.
type StrategyInput struct {
	Symbol            string
	BrokerSymbol      string
	Enabled           bool
	Direction         *string
	Lot               float64
	EntryMode         *string
	EntryPriceRef     *string
	MaxSlippagePoints *int
	ExitMode          *string
	TPMode            *string
	TPValue           *float64
	SLMode            *string
	SLValue           *float64
	TrailMode         *string
	TrailUnit         *string
	TrailDistance     *float64
	TrailStep         *float64
	TrailActivation   *float64
	TrailFloor        *float64
	TrailBETarget     *float64
	TrailBEOffset     *float64
	OppositeClose     bool
}

type CreateStrategyInput = StrategyInput
type UpdateStrategyInput = StrategyInput

func (s *StrategyService) Create(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
	input StrategyInput,
) (*model.Strategy, error) {
	account, err := s.accountRepository.FindByID(ctx, userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("find metatrader account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	strategy, err := buildStrategy(input)
	if err != nil {
		return nil, err
	}

	strategy.AccountID = accountID

	if err := s.strategyRepository.Create(ctx, userID, strategy); err != nil {
		if isDuplicateStrategy(err) {
			return nil, ErrStrategyAlreadyExists
		}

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
	input StrategyInput,
) (*model.Strategy, error) {
	existing, err := s.strategyRepository.FindByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("find metatrader strategy: %w", err)
	}

	if existing == nil {
		return nil, ErrStrategyNotFound
	}

	built, err := buildStrategy(input)
	if err != nil {
		return nil, err
	}

	built.ID = existing.ID
	built.AccountID = existing.AccountID
	built.CreatedAt = existing.CreatedAt

	if err := s.strategyRepository.Update(ctx, userID, built); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStrategyNotFound
		}

		if isDuplicateStrategy(err) {
			return nil, ErrStrategyAlreadyExists
		}

		return nil, fmt.Errorf("update metatrader strategy: %w", err)
	}

	return built, nil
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

func buildStrategy(input StrategyInput) (*model.Strategy, error) {
	symbolName := strings.TrimSpace(input.Symbol)
	if symbolName == "" {
		return nil, ErrStrategySymbolRequired
	}
	if utf8.RuneCountInString(symbolName) > 20 {
		return nil, ErrStrategySymbolTooLong
	}
	if strings.Contains(symbolName, " ") {
		return nil, ErrStrategySymbolHasSpaces
	}

	brokerSymbol := strings.TrimSpace(input.BrokerSymbol)
	if brokerSymbol == "" {
		return nil, ErrBrokerSymbolRequired
	}
	if utf8.RuneCountInString(brokerSymbol) > 50 {
		return nil, ErrBrokerSymbolTooLong
	}
	if strings.Contains(brokerSymbol, " ") {
		return nil, ErrBrokerSymbolHasSpaces
	}

	if input.Lot <= 0 {
		return nil, ErrStrategyLotInvalid
	}

	direction, err := validateDirection(input.Direction)
	if err != nil {
		return nil, err
	}

	entryMode, entryPriceRef, maxSlippage, err := validateEntry(input)
	if err != nil {
		return nil, err
	}

	exitMode, err := validateExitMode(input.ExitMode)
	if err != nil {
		return nil, err
	}

	strategy := &model.Strategy{
		Symbol:            symbolName,
		BrokerSymbol:      brokerSymbol,
		Enabled:           input.Enabled,
		Direction:         direction,
		Lot:               input.Lot,
		EntryMode:         entryMode,
		EntryPriceRef:     entryPriceRef,
		MaxSlippagePoints: maxSlippage,
		ExitMode:          exitMode,
		OppositeClose:     input.OppositeClose,
	}

	// TP/SL are valid for both exit modes: in trailing mode they act as
	// optional initial TP/SL (required by bridge trail_mode=step/bep).
	tpMode, err := validateTP(input.TPMode, input.TPValue)
	if err != nil {
		return nil, err
	}

	slMode, err := validateSL(input.SLMode, input.SLValue)
	if err != nil {
		return nil, err
	}

	strategy.TPMode = tpMode
	strategy.TPValue = input.TPValue
	strategy.SLMode = slMode
	strategy.SLValue = input.SLValue

	if exitMode == model.ExitModeTrailing {
		cfg, err := validateTrailing(input)
		if err != nil {
			return nil, err
		}

		strategy.TrailMode = &cfg.mode
		strategy.TrailUnit = &cfg.unit
		strategy.TrailDistance = cfg.distance
		strategy.TrailStep = cfg.step
		strategy.TrailActivation = cfg.activation
		strategy.TrailFloor = cfg.floor
		strategy.TrailBETarget = cfg.beTarget
		strategy.TrailBEOffset = cfg.beOffset
	}

	return strategy, nil
}

type trailingConfig struct {
	mode       model.TrailMode
	unit       model.TrailUnit
	distance   *float64
	step       *float64
	activation *float64
	floor      *float64
	beTarget   *float64
	beOffset   *float64
}

func validateDirection(direction *string) (model.Direction, error) {
	if direction == nil {
		return model.DirectionBoth, nil
	}

	trimmed := strings.TrimSpace(*direction)
	if trimmed == "" {
		return model.DirectionBoth, nil
	}

	switch model.Direction(trimmed) {
	case model.DirectionLong, model.DirectionShort, model.DirectionBoth:
		return model.Direction(trimmed), nil
	default:
		return "", ErrStrategyDirectionInvalid
	}
}

func validateEntry(input StrategyInput) (model.EntryMode, *model.EntryPriceRef, *int, error) {
	entryMode := model.EntryModeMarket
	if input.EntryMode != nil {
		if trimmed := strings.ToLower(strings.TrimSpace(*input.EntryMode)); trimmed != "" {
			entryMode = model.EntryMode(trimmed)
		}
	}

	switch entryMode {
	case model.EntryModeMarket, model.EntryModePending:
	default:
		return "", nil, nil, ErrStrategyEntryModeInvalid
	}

	var maxSlippage *int
	if input.MaxSlippagePoints != nil {
		value := *input.MaxSlippagePoints
		if value < 0 || value > 10000 {
			return "", nil, nil, ErrStrategyMaxSlippagePointsInvalid
		}
		maxSlippage = &value
	}

	if entryMode == model.EntryModeMarket {
		return entryMode, nil, maxSlippage, nil
	}

	if input.EntryPriceRef == nil || strings.TrimSpace(*input.EntryPriceRef) == "" {
		return "", nil, nil, ErrStrategyEntryPriceRefRequired
	}

	ref := model.EntryPriceRef(strings.ToLower(strings.TrimSpace(*input.EntryPriceRef)))
	switch ref {
	case model.EntryPriceZoneLow, model.EntryPriceZoneHigh, model.EntryPriceZoneMid:
	default:
		return "", nil, nil, ErrStrategyEntryPriceRefInvalid
	}

	// Limit orders fill at the requested price or better; slippage deviation
	// only applies to market orders.
	return entryMode, &ref, nil, nil
}

func validateExitMode(exitMode *string) (model.ExitMode, error) {
	if exitMode == nil {
		return model.ExitModeTPSL, nil
	}

	trimmed := strings.TrimSpace(*exitMode)
	if trimmed == "" {
		return model.ExitModeTPSL, nil
	}

	switch model.ExitMode(trimmed) {
	case model.ExitModeTPSL, model.ExitModeTrailing:
		return model.ExitMode(trimmed), nil
	default:
		return "", ErrStrategyExitModeInvalid
	}
}

func validateTrailing(input StrategyInput) (*trailingConfig, error) {
	trailMode := model.TrailModeDistance
	if input.TrailMode != nil {
		if trimmed := strings.TrimSpace(*input.TrailMode); trimmed != "" {
			trailMode = model.TrailMode(trimmed)
		}
	}

	switch trailMode {
	case model.TrailModeDistance, model.TrailModeStep, model.TrailModeBEP:
	default:
		return nil, ErrStrategyTrailModeInvalid
	}

	trailUnit := model.TrailUnitPoints
	if input.TrailUnit != nil {
		if trimmed := strings.TrimSpace(*input.TrailUnit); trimmed != "" {
			trailUnit = model.TrailUnit(trimmed)
		}
	}

	switch trailUnit {
	case model.TrailUnitPoints, model.TrailUnitPips:
	default:
		return nil, ErrStrategyTrailUnitInvalid
	}

	cfg := &trailingConfig{
		mode: trailMode,
		unit: trailUnit,
	}

	switch trailMode {
	case model.TrailModeDistance:
		if input.TrailDistance == nil {
			return nil, ErrStrategyTrailDistanceRequired
		}
		if *input.TrailDistance <= 0 {
			return nil, ErrStrategyTrailDistanceInvalid
		}

		distance := *input.TrailDistance
		step, err := nonNegativeTrailingValue(input.TrailStep, 0)
		if err != nil {
			return nil, err
		}
		activation, err := nonNegativeTrailingValue(input.TrailActivation, 0)
		if err != nil {
			return nil, err
		}
		floor, err := nonNegativeTrailingValue(input.TrailFloor, 0)
		if err != nil {
			return nil, err
		}

		cfg.distance = &distance
		cfg.step = step
		cfg.activation = activation
		cfg.floor = floor

	case model.TrailModeStep:
		if input.TrailStep == nil {
			return nil, ErrStrategyTrailStepRequired
		}
		if *input.TrailStep <= 0 {
			return nil, ErrStrategyTrailStepInvalid
		}

		step := *input.TrailStep
		activation, err := nonNegativeTrailingValue(input.TrailActivation, 0)
		if err != nil {
			return nil, err
		}
		floor, err := nonNegativeTrailingValue(input.TrailFloor, 0)
		if err != nil {
			return nil, err
		}

		cfg.step = &step
		cfg.activation = activation
		cfg.floor = floor

	case model.TrailModeBEP:
		if input.TrailBETarget == nil {
			return nil, ErrStrategyTrailBETargetRequired
		}
		if *input.TrailBETarget <= 0 {
			return nil, ErrStrategyTrailBETargetInvalid
		}

		beTarget := *input.TrailBETarget
		beOffset, err := nonNegativeTrailingValue(input.TrailBEOffset, 0)
		if err != nil {
			return nil, err
		}

		cfg.beTarget = &beTarget
		cfg.beOffset = beOffset
	}

	return cfg, nil
}

func nonNegativeTrailingValue(value *float64, fallback float64) (*float64, error) {
	if value == nil {
		v := fallback
		return &v, nil
	}

	if *value < 0 {
		return nil, ErrStrategyTrailValueInvalid
	}

	v := *value
	return &v, nil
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

func isDuplicateStrategy(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolationCode &&
		pgErr.ConstraintName == "symbol_strategies_account_symbol_unique"
}
