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

const strategySymbolColumns = `
	id,
	strategy_id,
	symbol,
	broker_symbol,
	enabled,
	direction,
	lot,
	tp_mode,
	tp_value,
	sl_mode,
	sl_value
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
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin create strategy: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO strategies (account_id, name, description)
		SELECT a.id, $2, $3
		FROM metatrader_accounts a
		WHERE a.id = $1 AND a.user_id = $4
		RETURNING id, created_at, updated_at
	`

	err = tx.QueryRow(
		ctx,
		query,
		strategy.AccountID,
		strategy.Name,
		strategy.Description,
		userID,
	).Scan(
		&strategy.ID,
		&strategy.CreatedAt,
		&strategy.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create strategy: %w", err)
	}

	if err := insertStrategySymbols(ctx, tx, strategy); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit create strategy: %w", err)
	}

	return nil
}

func (r *postgresStrategyRepository) FindByID(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Strategy, error) {
	query := `
		SELECT
			s.id,
			s.account_id,
			s.name,
			s.description,
			s.created_at,
			s.updated_at
		FROM strategies s
		JOIN metatrader_accounts a
			ON a.id = s.account_id
		WHERE
			s.id = $1
			AND a.user_id = $2
	`

	var strategy model.Strategy

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&strategy.ID,
		&strategy.AccountID,
		&strategy.Name,
		&strategy.Description,
		&strategy.CreatedAt,
		&strategy.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find strategy by ID: %w", err)
	}

	if err := r.loadStrategySymbols(ctx, &strategy); err != nil {
		return nil, err
	}

	return &strategy, nil
}

func (r *postgresStrategyRepository) FindAllByAccountID(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) ([]*model.Strategy, error) {
	query := `
		SELECT
			s.id,
			s.account_id,
			s.name,
			s.description,
			s.created_at,
			s.updated_at
		FROM strategies s
		JOIN metatrader_accounts a
			ON a.id = s.account_id
		WHERE
			a.user_id = $1
			AND s.account_id = $2
		ORDER BY s.created_at DESC, s.id ASC
	`

	rows, err := r.db.Query(ctx, query, userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("find strategies by account ID: %w", err)
	}
	defer rows.Close()

	strategies := make([]*model.Strategy, 0)

	for rows.Next() {
		var strategy model.Strategy

		if err := rows.Scan(
			&strategy.ID,
			&strategy.AccountID,
			&strategy.Name,
			&strategy.Description,
			&strategy.CreatedAt,
			&strategy.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan strategy: %w", err)
		}

		strategies = append(strategies, &strategy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate strategies: %w", err)
	}

	for _, strategy := range strategies {
		if err := r.loadStrategySymbols(ctx, strategy); err != nil {
			return nil, err
		}
	}

	return strategies, nil
}

func (r *postgresStrategyRepository) Update(
	ctx context.Context,
	userID uuid.UUID,
	strategy *model.Strategy,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin update strategy: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE strategies s
		SET
			name = $1,
			description = $2,
			updated_at = NOW()
		FROM metatrader_accounts a
		WHERE
			s.id = $3
			AND s.account_id = a.id
			AND a.user_id = $4
		RETURNING s.updated_at
	`

	err = tx.QueryRow(
		ctx,
		query,
		strategy.Name,
		strategy.Description,
		strategy.ID,
		userID,
	).Scan(&strategy.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update strategy: %w", err)
	}

	if _, err := tx.Exec(
		ctx,
		`DELETE FROM strategy_symbols WHERE strategy_id = $1`,
		strategy.ID,
	); err != nil {
		return fmt.Errorf("delete strategy symbols: %w", err)
	}

	if err := insertStrategySymbols(ctx, tx, strategy); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit update strategy: %w", err)
	}

	return nil
}

func (r *postgresStrategyRepository) AddSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	symbol *model.StrategySymbol,
) error {
	query := `
		INSERT INTO strategy_symbols (
			strategy_id,
			symbol,
			broker_symbol,
			enabled,
			direction,
			lot,
			tp_mode,
			tp_value,
			sl_mode,
			sl_value
		)
		SELECT s.id, $3, $4, $5, $6, $7, $8, $9, $10, $11
		FROM strategies s
		JOIN metatrader_accounts a
			ON a.id = s.account_id
		WHERE
			s.id = $1
			AND a.user_id = $2
		RETURNING id
	`

	symbol.StrategyID = strategyID

	err := r.db.QueryRow(
		ctx,
		query,
		strategyID,
		userID,
		symbol.Symbol,
		symbol.BrokerSymbol,
		symbol.Enabled,
		string(symbol.Direction),
		symbol.Lot,
		tpModeArg(symbol.TPMode),
		floatValue(symbol.TPValue),
		slModeArg(symbol.SLMode),
		floatValue(symbol.SLValue),
	).Scan(&symbol.ID)
	if err != nil {
		return fmt.Errorf("add strategy symbol: %w", err)
	}

	return nil
}

func (r *postgresStrategyRepository) DeleteSymbol(
	ctx context.Context,
	userID uuid.UUID,
	strategyID uuid.UUID,
	symbolID uuid.UUID,
) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM strategy_symbols ss
		 USING strategies s, metatrader_accounts a
		 WHERE ss.id = $1
		   AND ss.strategy_id = $2
		   AND s.id = ss.strategy_id
		   AND s.account_id = a.id
		   AND a.user_id = $3`,
		symbolID,
		strategyID,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("delete strategy symbol: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func (r *postgresStrategyRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM strategies s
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

func (r *postgresStrategyRepository) loadStrategySymbols(
	ctx context.Context,
	strategy *model.Strategy,
) error {
	query := `
		SELECT ` + strategySymbolColumns + `
		FROM strategy_symbols
		WHERE strategy_id = $1
		ORDER BY id ASC
	`

	rows, err := r.db.Query(ctx, query, strategy.ID)
	if err != nil {
		return fmt.Errorf("find strategy symbols: %w", err)
	}
	defer rows.Close()

	symbols := make([]model.StrategySymbol, 0)

	for rows.Next() {
		symbol, err := scanStrategySymbol(rows)
		if err != nil {
			return fmt.Errorf("scan strategy symbol: %w", err)
		}

		symbols = append(symbols, *symbol)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate strategy symbols: %w", err)
	}

	strategy.Symbols = symbols

	return nil
}

func insertStrategySymbols(
	ctx context.Context,
	tx pgx.Tx,
	strategy *model.Strategy,
) error {
	query := `
		INSERT INTO strategy_symbols (
			strategy_id,
			symbol,
			broker_symbol,
			enabled,
			direction,
			lot,
			tp_mode,
			tp_value,
			sl_mode,
			sl_value
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id
	`

	for i := range strategy.Symbols {
		symbol := &strategy.Symbols[i]
		symbol.StrategyID = strategy.ID

		err := tx.QueryRow(
			ctx,
			query,
			symbol.StrategyID,
			symbol.Symbol,
			symbol.BrokerSymbol,
			symbol.Enabled,
			string(symbol.Direction),
			symbol.Lot,
			tpModeArg(symbol.TPMode),
			floatValue(symbol.TPValue),
			slModeArg(symbol.SLMode),
			floatValue(symbol.SLValue),
		).Scan(&symbol.ID)
		if err != nil {
			return fmt.Errorf("insert strategy symbol: %w", err)
		}
	}

	return nil
}

func scanStrategySymbol(row rowScanner) (*model.StrategySymbol, error) {
	var symbol model.StrategySymbol
	var direction string
	var tpMode *string
	var slMode *string

	err := row.Scan(
		&symbol.ID,
		&symbol.StrategyID,
		&symbol.Symbol,
		&symbol.BrokerSymbol,
		&symbol.Enabled,
		&direction,
		&symbol.Lot,
		&tpMode,
		&symbol.TPValue,
		&slMode,
		&symbol.SLValue,
	)
	if err != nil {
		return nil, err
	}

	symbol.Direction = model.Direction(direction)

	if tpMode != nil {
		mode := model.TPMode(*tpMode)
		symbol.TPMode = &mode
	}

	if slMode != nil {
		mode := model.SLMode(*slMode)
		symbol.SLMode = &mode
	}

	return &symbol, nil
}

func tpModeArg(mode *model.TPMode) any {
	if mode == nil {
		return nil
	}

	return string(*mode)
}

func floatValue(value *float64) any {
	if value == nil {
		return nil
	}

	return *value
}

func slModeArg(mode *model.SLMode) any {
	if mode == nil {
		return nil
	}

	return string(*mode)
}
