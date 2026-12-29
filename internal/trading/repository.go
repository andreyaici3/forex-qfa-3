package trading

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Execution struct {
	ID              uuid.UUID
	SignalID        uuid.UUID
	AccountID       uuid.UUID
	StrategyID      *uuid.UUID
	Symbol          string
	BrokerSymbol    string
	Direction       string
	EntryMode       string
	OrderType       string
	Volume          float64
	RequestedPrice  *float64
	SL              *float64
	TP              *float64
	OpenPrice       *float64
	ClosePrice      *float64
	Profit          *float64
	NetProfit       *float64
	RunningProfit   *float64
	Ticket          *int64
	PositionTicket  *int64
	Status          string
	CloseReason     *string
	TrailingStarted bool
	LastError       *string
	RequestPayload  []byte
	ResponsePayload []byte
	OpenedAt        *time.Time
	ClosedAt        *time.Time
	ProfitSyncedAt  *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type HistoryItem struct {
	ID                uuid.UUID  `json:"id"`
	SignalID          uuid.UUID  `json:"signal_id"`
	AccountID         uuid.UUID  `json:"account_id"`
	StrategyID        *uuid.UUID `json:"strategy_id"`
	Symbol            string     `json:"symbol"`
	BrokerSymbol      string     `json:"broker_symbol"`
	Direction         string     `json:"direction"`
	EntryMode         string     `json:"entry_mode"`
	OrderType         string     `json:"order_type"`
	Volume            float64    `json:"volume"`
	RequestedPrice    *float64   `json:"requested_price"`
	OpenPrice         *float64   `json:"open_price"`
	ClosePrice        *float64   `json:"close_price"`
	SL                *float64   `json:"sl"`
	TP                *float64   `json:"tp"`
	Ticket            *int64     `json:"ticket"`
	PositionTicket    *int64     `json:"position_ticket"`
	Status            string     `json:"status"`
	CloseReason       *string    `json:"close_reason"`
	TrailingStarted   bool       `json:"trailing_started"`
	LastError         *string    `json:"last_error"`
	Profit            *float64   `json:"profit"`
	NetProfit         *float64   `json:"net_profit"`
	RunningProfit     *float64   `json:"running_profit"`
	OpenedAt          *time.Time `json:"opened_at"`
	ClosedAt          *time.Time `json:"closed_at"`
	ProfitSyncedAt    *time.Time `json:"profit_synced_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	SignalStatus      string     `json:"signal_status"`
	SignalHitTPCount  int        `json:"signal_hit_tp_count"`
	SignalTotalPips   float64    `json:"signal_total_pips"`
	SignalTargetCount int        `json:"signal_target_count"`
	SignalCloseReason *string    `json:"signal_close_reason"`
	SignalCreatedAt   time.Time  `json:"signal_created_at"`
	SignalClosedAt    *time.Time `json:"signal_closed_at"`
}

type HistorySummary struct {
	Total                int     `json:"total"`
	Pending              int     `json:"pending"`
	Open                 int     `json:"open"`
	Closed               int     `json:"closed"`
	Cancelled            int     `json:"cancelled"`
	Failed               int     `json:"failed"`
	Wins                 int     `json:"wins"`
	Losses               int     `json:"losses"`
	RealizedProfit       float64 `json:"realized_profit"`
	OpenRunningProfit    float64 `json:"open_running_profit"`
	WinRate              float64 `json:"win_rate"`
	SignalTPClosedCount  int     `json:"signal_tp_closed_count"`
	SignalTPButLossCount int     `json:"signal_tp_but_loss_count"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const execColumns = `
	id, signal_id, account_id, strategy_id, symbol, broker_symbol, direction,
	entry_mode, order_type, volume, requested_price, sl, tp, ticket,
	position_ticket, status, close_reason, trailing_started, last_error,
	request_payload::text, response_payload::text,
	open_price, close_price, profit, net_profit, running_profit,
	opened_at, closed_at, profit_synced_at, created_at, updated_at
`

func scanExecution(row interface{ Scan(...any) error }) (*Execution, error) {
	var e Execution
	var reqRaw, respRaw *string
	err := row.Scan(
		&e.ID, &e.SignalID, &e.AccountID, &e.StrategyID, &e.Symbol, &e.BrokerSymbol,
		&e.Direction, &e.EntryMode, &e.OrderType, &e.Volume, &e.RequestedPrice,
		&e.SL, &e.TP, &e.Ticket, &e.PositionTicket, &e.Status, &e.CloseReason,
		&e.TrailingStarted, &e.LastError, &reqRaw, &respRaw,
		&e.OpenPrice, &e.ClosePrice, &e.Profit, &e.NetProfit, &e.RunningProfit,
		&e.OpenedAt, &e.ClosedAt, &e.ProfitSyncedAt, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if reqRaw != nil {
		e.RequestPayload = []byte(*reqRaw)
	}
	if respRaw != nil {
		e.ResponsePayload = []byte(*respRaw)
	}
	return &e, nil
}

func (r *Repository) Insert(ctx context.Context, e *Execution) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO signal_executions (
			id, signal_id, account_id, strategy_id, symbol, broker_symbol, direction,
			entry_mode, order_type, volume, requested_price, sl, tp, ticket,
			position_ticket, status, close_reason, trailing_started, last_error,
			request_payload, response_payload
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20::jsonb,$21::jsonb)
		RETURNING created_at, updated_at
	`, e.ID, e.SignalID, e.AccountID, e.StrategyID, e.Symbol, e.BrokerSymbol, e.Direction,
		e.EntryMode, e.OrderType, e.Volume, e.RequestedPrice, e.SL, e.TP, e.Ticket,
		e.PositionTicket, e.Status, e.CloseReason, e.TrailingStarted, e.LastError,
		jsonText(e.RequestPayload), jsonText(e.ResponsePayload),
	).Scan(&e.CreatedAt, &e.UpdatedAt)
}

func jsonText(raw []byte) string {
	if len(raw) == 0 {
		return "null"
	}
	return string(raw)
}

func (r *Repository) FindBySignalAccount(ctx context.Context, signalID, accountID uuid.UUID) (*Execution, error) {
	e, err := scanExecution(r.db.QueryRow(ctx, `SELECT `+execColumns+` FROM signal_executions WHERE signal_id = $1 AND account_id = $2`, signalID, accountID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find execution: %w", err)
	}
	return e, nil
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*Execution, error) {
	e, err := scanExecution(r.db.QueryRow(ctx, `SELECT `+execColumns+` FROM signal_executions WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return e, nil
}

func (r *Repository) ListActiveByAccountSymbol(ctx context.Context, accountID uuid.UUID, symbol string) ([]*Execution, error) {
	rows, err := r.db.Query(ctx, `SELECT `+execColumns+` FROM signal_executions
		WHERE account_id = $1 AND LOWER(symbol) = LOWER($2) AND status IN ('pending','open')
		ORDER BY created_at ASC`, accountID, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Execution{}
	for rows.Next() {
		e, err := scanExecution(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) ListActiveBySignal(ctx context.Context, signalID uuid.UUID) ([]*Execution, error) {
	rows, err := r.db.Query(ctx, `SELECT `+execColumns+` FROM signal_executions
		WHERE signal_id = $1 AND status IN ('pending','open') ORDER BY created_at ASC`, signalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Execution{}
	for rows.Next() {
		e, err := scanExecution(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) ListSyncable(ctx context.Context) ([]*Execution, error) {
	rows, err := r.db.Query(ctx, `SELECT `+execColumns+` FROM signal_executions
		WHERE status IN ('pending','open')
		ORDER BY created_at ASC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Execution{}
	for rows.Next() {
		e, err := scanExecution(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) listExecutions(ctx context.Context, query string, args ...any) ([]*Execution, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Execution{}
	for rows.Next() {
		e, err := scanExecution(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) ListActiveByAccount(ctx context.Context, accountID uuid.UUID) ([]*Execution, error) {
	return r.listExecutions(ctx, `SELECT `+execColumns+` FROM signal_executions
		WHERE account_id = $1 AND status IN ('pending','open')
		ORDER BY created_at ASC LIMIT 500`, accountID)
}

func (r *Repository) ListClosedMissingProfit(ctx context.Context, accountID uuid.UUID) ([]*Execution, error) {
	return r.listExecutions(ctx, `SELECT `+execColumns+` FROM signal_executions
		WHERE account_id = $1 AND status = 'closed'
		  AND (ticket IS NOT NULL OR position_ticket IS NOT NULL)
		  AND (profit_synced_at IS NULL OR (net_profit IS NULL AND profit IS NULL))
		ORDER BY created_at DESC LIMIT 500`, accountID)
}

func (r *Repository) ListClosedMissingProfitAll(ctx context.Context) ([]*Execution, error) {
	return r.listExecutions(ctx, `SELECT `+execColumns+` FROM signal_executions
		WHERE status = 'closed'
		  AND (ticket IS NOT NULL OR position_ticket IS NOT NULL)
		  AND (profit_synced_at IS NULL OR (net_profit IS NULL AND profit IS NULL))
		  AND profit_sync_attempts < 5
		  AND COALESCE(closed_at, updated_at) > NOW() - INTERVAL '24 hours'
		ORDER BY created_at DESC LIMIT 100`)
}

func (r *Repository) UpdateResult(ctx context.Context, id uuid.UUID, ticket, positionTicket *int64, status string, reqRaw, respRaw []byte, lastErr *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE signal_executions SET
			ticket = COALESCE($2, ticket),
			position_ticket = COALESCE($3, position_ticket),
			status = $4, last_error = $5,
			opened_at = CASE WHEN $4 = 'open' THEN COALESCE(opened_at, NOW()) ELSE opened_at END,
			request_payload = COALESCE($6::jsonb, request_payload),
			response_payload = COALESCE($7::jsonb, response_payload),
			updated_at = NOW()
		WHERE id = $1
	`, id, ticket, positionTicket, status, lastErr, nullableJSON(reqRaw), nullableJSON(respRaw))
	return err
}

func nullableJSON(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	return string(raw)
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status string, closeReason *string, lastErr *string) error {
	_, err := r.db.Exec(ctx, `UPDATE signal_executions SET
		status = $2, close_reason = COALESCE($3, close_reason), last_error = $4,
		closed_at = CASE WHEN $2 IN ('closed','cancelled') THEN COALESCE(closed_at, NOW()) ELSE closed_at END,
		updated_at = NOW()
		WHERE id = $1`, id, status, closeReason, lastErr)
	return err
}

func (r *Repository) UpdateError(ctx context.Context, id uuid.UUID, lastErr *string) error {
	_, err := r.db.Exec(ctx, `UPDATE signal_executions SET last_error = $2, updated_at = NOW() WHERE id = $1`, id, lastErr)
	return err
}

func (r *Repository) MarkTrailingStarted(ctx context.Context, id uuid.UUID, started bool) error {
	_, err := r.db.Exec(ctx, `UPDATE signal_executions SET trailing_started = $2, updated_at = NOW() WHERE id = $1`, id, started)
	return err
}

func (r *Repository) UpdateOrderSpec(ctx context.Context, id uuid.UUID, price, sl, tp *float64) error {
	_, err := r.db.Exec(ctx, `UPDATE signal_executions SET requested_price = $2, sl = $3, tp = $4, updated_at = NOW() WHERE id = $1`, id, price, sl, tp)
	return err
}

// EnsureOpenInfo persists only the one-time transition to open and fills a
// missing entry price. Running profit is intentionally not stored here; it is
// read live from the bridge for display. The WHERE clause makes repeated sync
// ticks no-op once status=open and open_price is present.
func (r *Repository) EnsureOpenInfo(ctx context.Context, id uuid.UUID, openPrice *float64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE signal_executions SET
			status = 'open',
			open_price = COALESCE(open_price, $2),
			opened_at = COALESCE(opened_at, NOW()),
			running_profit = NULL,
			last_error = NULL,
			updated_at = NOW()
		WHERE id = $1
		  AND (status <> 'open' OR ($2 IS NOT NULL AND open_price IS NULL))
	`, id, openPrice)
	return err
}

// UpdateClosedSnapshot records realized result from the bridge for a closed
// execution.
func (r *Repository) UpdateClosedSnapshot(
	ctx context.Context,
	id uuid.UUID,
	closeReason string,
	openPrice, closePrice, profit, netProfit *float64,
	closedAt time.Time,
) error {
	_, err := r.db.Exec(ctx, `
		UPDATE signal_executions SET
			status = 'closed',
			close_reason = CASE
				WHEN close_reason IN ('opposite', 'full_tp') THEN close_reason
				ELSE $2
			END,
			open_price = COALESCE($3, open_price),
			close_price = COALESCE($4, close_price),
			profit = COALESCE($5, profit),
			net_profit = COALESCE($6, net_profit),
			running_profit = NULL,
			closed_at = COALESCE(closed_at, $7),
			profit_synced_at = NOW(),
			profit_sync_attempts = 0,
			last_error = NULL,
			updated_at = NOW()
		WHERE id = $1
	`, id, closeReason, openPrice, closePrice, profit, netProfit, closedAt)
	return err
}

func (r *Repository) IncrementProfitSyncAttempt(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE signal_executions
		SET profit_sync_attempts = profit_sync_attempts + 1, updated_at = NOW()
		WHERE id = $1 AND profit_synced_at IS NULL`, id)
	return err
}

func (r *Repository) ListHistoryByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*HistoryItem, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := r.db.Query(ctx, `
		SELECT
			e.id, e.signal_id, e.account_id, e.strategy_id, e.symbol, e.broker_symbol, e.direction,
			e.entry_mode, e.order_type, e.volume, e.requested_price, e.open_price, e.close_price,
			e.sl, e.tp, e.ticket, e.position_ticket, e.status, e.close_reason, e.trailing_started,
			e.last_error, e.profit, e.net_profit, e.running_profit, e.opened_at, e.closed_at,
			e.profit_synced_at, e.created_at, e.updated_at,
			s.status, s.hit_tp_count, s.total_pips,
			COALESCE(jsonb_array_length(s.take_profit_targets), 0),
			s.close_reason, s.created_at, s.closed_at
		FROM signal_executions e
		JOIN signals s ON s.id = e.signal_id
		WHERE e.account_id = $1
		ORDER BY e.created_at DESC
		LIMIT $2 OFFSET $3
	`, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list execution history: %w", err)
	}
	defer rows.Close()

	out := make([]*HistoryItem, 0)
	for rows.Next() {
		var h HistoryItem
		if err := rows.Scan(
			&h.ID, &h.SignalID, &h.AccountID, &h.StrategyID, &h.Symbol, &h.BrokerSymbol, &h.Direction,
			&h.EntryMode, &h.OrderType, &h.Volume, &h.RequestedPrice, &h.OpenPrice, &h.ClosePrice,
			&h.SL, &h.TP, &h.Ticket, &h.PositionTicket, &h.Status, &h.CloseReason, &h.TrailingStarted,
			&h.LastError, &h.Profit, &h.NetProfit, &h.RunningProfit, &h.OpenedAt, &h.ClosedAt,
			&h.ProfitSyncedAt, &h.CreatedAt, &h.UpdatedAt,
			&h.SignalStatus, &h.SignalHitTPCount, &h.SignalTotalPips,
			&h.SignalTargetCount, &h.SignalCloseReason, &h.SignalCreatedAt, &h.SignalClosedAt,
		); err != nil {
			return nil, fmt.Errorf("scan execution history: %w", err)
		}
		out = append(out, &h)
	}
	return out, rows.Err()
}

func (r *Repository) HistorySummary(ctx context.Context, accountID uuid.UUID) (*HistorySummary, error) {
	var s HistorySummary
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE e.status = 'pending')::int,
			COUNT(*) FILTER (WHERE e.status = 'open')::int,
			COUNT(*) FILTER (WHERE e.status = 'closed')::int,
			COUNT(*) FILTER (WHERE e.status = 'cancelled')::int,
			COUNT(*) FILTER (WHERE e.status = 'failed')::int,
			COUNT(*) FILTER (WHERE e.status = 'closed' AND COALESCE(e.net_profit, e.profit) > 0)::int,
			COUNT(*) FILTER (WHERE e.status = 'closed' AND COALESCE(e.net_profit, e.profit) < 0)::int,
			COALESCE(SUM(COALESCE(e.net_profit, e.profit)) FILTER (WHERE e.status = 'closed'), 0)::float8,
			COALESCE(SUM(e.running_profit) FILTER (WHERE e.status = 'open'), 0)::float8,
			COUNT(*) FILTER (WHERE e.status = 'closed' AND s.hit_tp_count > 0)::int,
			COUNT(*) FILTER (WHERE e.status = 'closed' AND s.hit_tp_count > 0 AND COALESCE(e.net_profit, e.profit) < 0)::int
		FROM signal_executions e
		JOIN signals s ON s.id = e.signal_id
		WHERE e.account_id = $1
	`, accountID).Scan(
		&s.Total, &s.Pending, &s.Open, &s.Closed, &s.Cancelled, &s.Failed,
		&s.Wins, &s.Losses, &s.RealizedProfit, &s.OpenRunningProfit,
		&s.SignalTPClosedCount, &s.SignalTPButLossCount,
	)
	if err != nil {
		return nil, fmt.Errorf("execution history summary: %w", err)
	}
	decided := s.Wins + s.Losses
	if decided > 0 {
		s.WinRate = float64(s.Wins) / float64(decided) * 100
	}
	return &s, nil
}
