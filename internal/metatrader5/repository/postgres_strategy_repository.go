package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const strategyColumns = `
	s.id,
	s.account_id,
	s.symbol,
	s.broker_symbol,
	s.enabled,
	s.direction,
	s.lot,
	s.entry_mode,
	s.entry_price_ref,
	s.max_slippage_points,
	s.exit_mode,
	s.tp_mode,
	s.tp_value,
	s.sl_mode,
	s.sl_value,
	s.trail_mode,
	s.trail_unit,
	s.trail_distance,
	s.trail_step,
	s.trail_activation,
	s.trail_floor,
	s.trail_be_target,
	s.trail_be_offset,
	s.opposite_close,
	s.created_at,
	s.updated_at
`

type postgresStrategyRepository struct {
	db *pgxpool.Pool
}

func NewPostgresStrategyRepository(db *pgxpool.Pool) *postgresStrategyRepository {
	return &postgresStrategyRepository{
		db: db,
	}
}

func (r *postgresStrategyRepository) Create(
	ctx context.Context,
	userID uuid.UUID,
	strategy *model.Strategy,
) error {
	query := `
		INSERT INTO symbol_strategies (
			account_id,
			symbol,
			broker_symbol,
			enabled,
			direction,
			lot,
			entry_mode,
			entry_price_ref,
			max_slippage_points,
			exit_mode,
			tp_mode,
			tp_value,
			sl_mode,
			sl_value,
			trail_mode,
			trail_unit,
			trail_distance,
			trail_step,
			trail_activation,
			trail_floor,
			trail_be_target,
			trail_be_offset,
			opposite_close
		)
		SELECT a.id, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23
		FROM metatrader_accounts a
		WHERE a.id = $1 AND a.user_id = $24
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		strategy.AccountID,
		strategy.Symbol,
		strategy.BrokerSymbol,
		strategy.Enabled,
		string(strategy.Direction),
		strategy.Lot,
		string(strategy.EntryMode),
		entryPriceRefArg(strategy.EntryPriceRef),
		intValue(strategy.MaxSlippagePoints),
		string(strategy.ExitMode),
		tpModeArg(strategy.TPMode),
		floatValue(strategy.TPValue),
		slModeArg(strategy.SLMode),
		floatValue(strategy.SLValue),
		trailModeArg(strategy.TrailMode),
		trailUnitArg(strategy.TrailUnit),
		floatValue(strategy.TrailDistance),
		floatValue(strategy.TrailStep),
		floatValue(strategy.TrailActivation),
		floatValue(strategy.TrailFloor),
		floatValue(strategy.TrailBETarget),
		floatValue(strategy.TrailBEOffset),
		strategy.OppositeClose,
		userID,
	).Scan(
		&strategy.ID,
		&strategy.CreatedAt,
		&strategy.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create strategy: %w", err)
	}

	return nil
}

func (r *postgresStrategyRepository) FindByID(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Strategy, error) {
	query := `
		SELECT ` + strategyColumns + `
		FROM symbol_strategies s
		JOIN metatrader_accounts a
			ON a.id = s.account_id
		WHERE s.id = $1 AND a.user_id = $2
	`

	strategy, err := scanStrategy(r.db.QueryRow(ctx, query, id, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find strategy by ID: %w", err)
	}

	return strategy, nil
}

func (r *postgresStrategyRepository) FindAllByAccountID(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) ([]*model.Strategy, error) {
	query := `
		SELECT ` + strategyColumns + `
		FROM symbol_strategies s
		JOIN metatrader_accounts a
			ON a.id = s.account_id
		WHERE a.user_id = $1 AND s.account_id = $2
		ORDER BY s.created_at DESC, s.id ASC
	`

	rows, err := r.db.Query(ctx, query, userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("find strategies by account ID: %w", err)
	}
	defer rows.Close()

	strategies := make([]*model.Strategy, 0)

	for rows.Next() {
		strategy, err := scanStrategy(rows)
		if err != nil {
			return nil, fmt.Errorf("scan strategy: %w", err)
		}

		strategies = append(strategies, strategy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate strategies: %w", err)
	}

	return strategies, nil
}

func (r *postgresStrategyRepository) Update(
	ctx context.Context,
	userID uuid.UUID,
	strategy *model.Strategy,
) error {
	query := `
		UPDATE symbol_strategies s
		SET
			symbol = $1,
			broker_symbol = $2,
			enabled = $3,
			direction = $4,
			lot = $5,
			entry_mode = $6,
			entry_price_ref = $7,
			max_slippage_points = $8,
			exit_mode = $9,
			tp_mode = $10,
			tp_value = $11,
			sl_mode = $12,
			sl_value = $13,
			trail_mode = $14,
			trail_unit = $15,
			trail_distance = $16,
			trail_step = $17,
			trail_activation = $18,
			trail_floor = $19,
			trail_be_target = $20,
			trail_be_offset = $21,
			opposite_close = $22,
			updated_at = NOW()
		FROM metatrader_accounts a
		WHERE s.id = $23 AND s.account_id = a.id AND a.user_id = $24
		RETURNING s.updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		strategy.Symbol,
		strategy.BrokerSymbol,
		strategy.Enabled,
		string(strategy.Direction),
		strategy.Lot,
		string(strategy.EntryMode),
		entryPriceRefArg(strategy.EntryPriceRef),
		intValue(strategy.MaxSlippagePoints),
		string(strategy.ExitMode),
		tpModeArg(strategy.TPMode),
		floatValue(strategy.TPValue),
		slModeArg(strategy.SLMode),
		floatValue(strategy.SLValue),
		trailModeArg(strategy.TrailMode),
		trailUnitArg(strategy.TrailUnit),
		floatValue(strategy.TrailDistance),
		floatValue(strategy.TrailStep),
		floatValue(strategy.TrailActivation),
		floatValue(strategy.TrailFloor),
		floatValue(strategy.TrailBETarget),
		floatValue(strategy.TrailBEOffset),
		strategy.OppositeClose,
		strategy.ID,
		userID,
	).Scan(&strategy.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update strategy: %w", err)
	}

	return nil
}

func (r *postgresStrategyRepository) FindEligibleBySymbol(
	ctx context.Context,
	symbol string,
) ([]*model.Strategy, error) {
	query := `
		SELECT ` + strategyColumns + `
		FROM symbol_strategies s
		JOIN metatrader_accounts a ON a.id = s.account_id
		JOIN metatrader_bridges b ON b.account_id = a.id
		WHERE LOWER(s.symbol) = LOWER($1)
		  AND s.enabled = TRUE
		  AND a.expires_at IS NOT NULL
		  AND a.expires_at > NOW()
		ORDER BY s.created_at ASC, s.id ASC
	`
	rows, err := r.db.Query(ctx, query, symbol)
	if err != nil {
		return nil, fmt.Errorf("find eligible strategies by symbol: %w", err)
	}
	defer rows.Close()
	out := make([]*model.Strategy, 0)
	for rows.Next() {
		st, err := scanStrategy(rows)
		if err != nil {
			return nil, fmt.Errorf("scan eligible strategy: %w", err)
		}
		out = append(out, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate eligible strategies: %w", err)
	}
	return out, nil
}

func (r *postgresStrategyRepository) FindByIDUnscoped(
	ctx context.Context,
	id uuid.UUID,
) (*model.Strategy, error) {
	query := `
		SELECT ` + strategyColumns + `
		FROM symbol_strategies s
		WHERE s.id = $1
	`
	strategy, err := scanStrategy(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find strategy by ID unscoped: %w", err)
	}
	return strategy, nil
}

func (r *postgresStrategyRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM symbol_strategies s
		 USING metatrader_accounts a
		 WHERE s.id = $1 AND s.account_id = a.id AND a.user_id = $2`,
		id,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("delete strategy: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func scanStrategy(row rowScanner) (*model.Strategy, error) {
	var strategy model.Strategy
	var direction string
	var entryMode string
	var entryPriceRef *string
	var exitMode string
	var tpMode *string
	var slMode *string
	var trailMode *string
	var trailUnit *string

	err := row.Scan(
		&strategy.ID,
		&strategy.AccountID,
		&strategy.Symbol,
		&strategy.BrokerSymbol,
		&strategy.Enabled,
		&direction,
		&strategy.Lot,
		&entryMode,
		&entryPriceRef,
		&strategy.MaxSlippagePoints,
		&exitMode,
		&tpMode,
		&strategy.TPValue,
		&slMode,
		&strategy.SLValue,
		&trailMode,
		&trailUnit,
		&strategy.TrailDistance,
		&strategy.TrailStep,
		&strategy.TrailActivation,
		&strategy.TrailFloor,
		&strategy.TrailBETarget,
		&strategy.TrailBEOffset,
		&strategy.OppositeClose,
		&strategy.CreatedAt,
		&strategy.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	strategy.Direction = model.Direction(direction)
	strategy.EntryMode = model.EntryMode(entryMode)
	if strategy.EntryMode == "" {
		strategy.EntryMode = model.EntryModeMarket
	}
	if entryPriceRef != nil {
		ref := model.EntryPriceRef(*entryPriceRef)
		strategy.EntryPriceRef = &ref
	}
	strategy.ExitMode = model.ExitMode(exitMode)

	if tpMode != nil {
		mode := model.TPMode(*tpMode)
		strategy.TPMode = &mode
	}

	if slMode != nil {
		mode := model.SLMode(*slMode)
		strategy.SLMode = &mode
	}

	if trailMode != nil {
		mode := model.TrailMode(*trailMode)
		strategy.TrailMode = &mode
	}

	if trailUnit != nil {
		unit := model.TrailUnit(*trailUnit)
		strategy.TrailUnit = &unit
	}

	return &strategy, nil
}

func tpModeArg(mode *model.TPMode) any {
	if mode == nil {
		return nil
	}

	return string(*mode)
}

func slModeArg(mode *model.SLMode) any {
	if mode == nil {
		return nil
	}

	return string(*mode)
}

func trailModeArg(mode *model.TrailMode) any {
	if mode == nil {
		return nil
	}

	return string(*mode)
}

func trailUnitArg(unit *model.TrailUnit) any {
	if unit == nil {
		return nil
	}

	return string(*unit)
}

func entryPriceRefArg(ref *model.EntryPriceRef) any {
	if ref == nil {
		return nil
	}
	return string(*ref)
}

func intValue(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func floatValue(value *float64) any {
	if value == nil {
		return nil
	}

	return *value
}
