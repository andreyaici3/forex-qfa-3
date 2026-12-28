package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const signalColumns = `
	id,
	symbol,
	chat_id,
	direction,
	zone,
	zone_low,
	zone_high,
	take_profit,
	take_profit_targets::text,
	hit_tp_count,
	total_pips,
	status,
	close_reason,
	closed_by_signal_id,
	closed_at,
	raw_payload::text,
	created_at,
	updated_at
`

type postgresSignalRepository struct {
	db *pgxpool.Pool
}

func NewPostgresSignalRepository(db *pgxpool.Pool) *postgresSignalRepository {
	return &postgresSignalRepository{db: db}
}

func (r *postgresSignalRepository) FindActive(
	ctx context.Context,
	chatID string,
	symbol string,
) (*model.Signal, error) {
	query := `
		SELECT ` + signalColumns + `
		FROM signals
		WHERE chat_id = $1 AND symbol = $2 AND status = 'active'
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`

	signal, err := scanSignal(r.db.QueryRow(ctx, query, chatID, strings.ToUpper(symbol)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find active signal: %w", err)
	}

	return signal, nil
}

func (r *postgresSignalRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Signal, error) {
	query := `
		SELECT ` + signalColumns + `
		FROM signals
		WHERE id = $1
	`

	signal, err := scanSignal(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find signal by ID: %w", err)
	}

	return signal, nil
}

func (r *postgresSignalRepository) List(
	ctx context.Context,
	filter ListFilter,
) ([]*model.Signal, error) {
	if filter.Limit <= 0 {
		filter.Limit = 100
	}

	query := `
		SELECT ` + signalColumns + `
		FROM signals
		WHERE ($1 = '' OR status = $1)
		  AND ($2 = '' OR symbol = $2)
		  AND ($3 = '' OR chat_id = $3)
		ORDER BY created_at DESC, id ASC
		LIMIT $4
	`

	rows, err := r.db.Query(
		ctx,
		query,
		filter.Status,
		strings.ToUpper(filter.Symbol),
		filter.ChatID,
		filter.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list signals: %w", err)
	}
	defer rows.Close()

	signals := make([]*model.Signal, 0)

	for rows.Next() {
		signal, err := scanSignal(rows)
		if err != nil {
			return nil, fmt.Errorf("scan signal: %w", err)
		}

		signals = append(signals, signal)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate signals: %w", err)
	}

	return signals, nil
}

func (r *postgresSignalRepository) Create(
	ctx context.Context,
	signal *model.Signal,
) error {
	return insertSignal(ctx, r.db, signal)
}

func (r *postgresSignalRepository) UpdateEntry(
	ctx context.Context,
	signal *model.Signal,
) error {
	targetsJSON, rawJSON, err := marshalSignalJSON(signal)
	if err != nil {
		return err
	}

	query := `
		UPDATE signals
		SET
			zone = $1,
			zone_low = $2,
			zone_high = $3,
			take_profit = $4,
			take_profit_targets = $5::jsonb,
			raw_payload = $6::jsonb,
			updated_at = NOW()
		WHERE id = $7 AND status = 'active'
		RETURNING updated_at
	`

	err = r.db.QueryRow(
		ctx,
		query,
		signal.Zone,
		floatPtrArg(signal.ZoneLow),
		floatPtrArg(signal.ZoneHigh),
		signal.TakeProfit,
		targetsJSON,
		rawJSON,
		signal.ID,
	).Scan(&signal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update signal entry: %w", err)
	}

	return nil
}

func (r *postgresSignalRepository) CloseAndCreate(
	ctx context.Context,
	previous *model.Signal,
	next *model.Signal,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin close and create signal: %w", err)
	}
	defer tx.Rollback(ctx)

	if previous != nil {
		// Close first so the partial unique index on active signals releases
		// (chat_id, symbol). closed_by_signal_id is filled after next is
		// inserted because the FK points to the new signal row.
		tag, err := tx.Exec(
			ctx,
			`UPDATE signals
			 SET status = 'closed',
			     close_reason = $2,
			     closed_by_signal_id = NULL,
			     closed_at = $3,
			     updated_at = NOW()
			 WHERE id = $1 AND status = 'active'`,
			previous.ID,
			previous.CloseReason,
			previous.ClosedAt,
		)
		if err != nil {
			return fmt.Errorf("close previous signal: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
	}

	if err := insertSignal(ctx, tx, next); err != nil {
		return err
	}

	if previous != nil && previous.ClosedBySignalID != nil {
		if _, err := tx.Exec(
			ctx,
			`UPDATE signals
			 SET closed_by_signal_id = $2,
			     updated_at = NOW()
			 WHERE id = $1`,
			previous.ID,
			*previous.ClosedBySignalID,
		); err != nil {
			return fmt.Errorf("link previous signal to new signal: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit close and create signal: %w", err)
	}

	return nil
}

func (r *postgresSignalRepository) RecordTPHit(
	ctx context.Context,
	signalID uuid.UUID,
	direction model.Direction,
	tpIndex *int,
	hitTP string,
	pips *float64,
	rawPayload []byte,
) (*model.SignalTPHit, bool, error) {
	rawJSON := string(normalizeRaw(rawPayload))

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin record TP hit: %w", err)
	}
	defer tx.Rollback(ctx)

	var currentCount int
	var targetCount int
	err = tx.QueryRow(
		ctx,
		`SELECT hit_tp_count, jsonb_array_length(take_profit_targets)
		 FROM signals
		 WHERE id = $1 AND status = 'active' AND direction = $2
		 FOR UPDATE`,
		signalID,
		string(direction),
	).Scan(&currentCount, &targetCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, pgx.ErrNoRows
		}

		return nil, false, fmt.Errorf("lock active signal: %w", err)
	}

	// Idempotency guard 1: explicit tp_index already recorded.
	if tpIndex != nil {
		existing, err := findHit(ctx, tx, `SELECT `+tpHitColumns+`
			FROM signal_tp_hits
			WHERE signal_id = $1 AND tp_number = $2`, signalID, *tpIndex)
		if err == nil {
			return existing, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("find existing TP hit by index: %w", err)
		}
	}

	// Idempotency guard 2: same pips already recorded (also covers legacy
	// hit_tp payloads without tp_index).
	if pips != nil {
		existing, err := findHit(ctx, tx, `SELECT `+tpHitColumns+`
			FROM signal_tp_hits
			WHERE signal_id = $1 AND pips = $2::numeric(18,4)
			ORDER BY tp_number ASC
			LIMIT 1`, signalID, *pips)
		if err == nil {
			return existing, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("find existing TP hit by pips: %w", err)
		}
	}

	tpNumber := currentCount + 1
	if tpIndex != nil {
		tpNumber = *tpIndex
	}

	var hit model.SignalTPHit
	var hitPips *float64
	var hitRaw string

	err = tx.QueryRow(
		ctx,
		`INSERT INTO signal_tp_hits (signal_id, tp_number, hit_tp, pips, raw_payload)
		 VALUES ($1, $2, $3, $4, $5::jsonb)
		 RETURNING id, signal_id, tp_number, hit_tp, pips, raw_payload::text, created_at`,
		signalID,
		tpNumber,
		hitTP,
		floatPtrArg(pips),
		rawJSON,
	).Scan(
		&hit.ID,
		&hit.SignalID,
		&hit.TPNumber,
		&hit.HitTP,
		&hitPips,
		&hitRaw,
		&hit.CreatedAt,
	)
	if err != nil {
		return nil, false, fmt.Errorf("insert TP hit: %w", err)
	}

	if _, err := tx.Exec(
		ctx,
		`UPDATE signals
		 SET
			hit_tp_count = GREATEST(hit_tp_count, $2),
			total_pips = CASE
				WHEN $2::int > hit_tp_count THEN COALESCE($3::numeric(18,4), total_pips)
				ELSE total_pips
			END,
			status = CASE
				WHEN $4::int > 0 AND $2::int >= $4::int THEN 'closed'
				ELSE status
			END,
			close_reason = CASE
				WHEN $4::int > 0 AND $2::int >= $4::int THEN 'full_tp'
				ELSE close_reason
			END,
			closed_at = CASE
				WHEN $4::int > 0 AND $2::int >= $4::int THEN NOW()
				ELSE closed_at
			END,
			updated_at = NOW()
		 WHERE id = $1`,
		signalID,
		tpNumber,
		floatPtrArg(pips),
		targetCount,
	); err != nil {
		return nil, false, fmt.Errorf("update signal TP total: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit record TP hit: %w", err)
	}

	hit.Pips = hitPips
	if hitRaw != "" {
		hit.RawPayload = json.RawMessage(hitRaw)
	}

	return &hit, false, nil
}

const tpHitColumns = `id, signal_id, tp_number, hit_tp, pips, raw_payload::text, created_at`

func findHit(ctx context.Context, q queryRower, query string, args ...any) (*model.SignalTPHit, error) {
	hit, err := scanTPHit(q.QueryRow(ctx, query, args...))
	if err != nil {
		return nil, err
	}

	return hit, nil
}

func scanTPHit(row rowScanner) (*model.SignalTPHit, error) {
	var hit model.SignalTPHit
	var pips *float64
	var raw string

	if err := row.Scan(
		&hit.ID,
		&hit.SignalID,
		&hit.TPNumber,
		&hit.HitTP,
		&pips,
		&raw,
		&hit.CreatedAt,
	); err != nil {
		return nil, err
	}

	hit.Pips = pips
	if raw != "" {
		hit.RawPayload = json.RawMessage(raw)
	}

	return &hit, nil
}

func (r *postgresSignalRepository) ListHits(
	ctx context.Context,
	signalID uuid.UUID,
) ([]*model.SignalTPHit, error) {
	query := `
		SELECT ` + tpHitColumns + `
		FROM signal_tp_hits
		WHERE signal_id = $1
		ORDER BY tp_number ASC
	`

	rows, err := r.db.Query(ctx, query, signalID)
	if err != nil {
		return nil, fmt.Errorf("list signal TP hits: %w", err)
	}
	defer rows.Close()

	hits := make([]*model.SignalTPHit, 0)

	for rows.Next() {
		hit, err := scanTPHit(rows)
		if err != nil {
			return nil, fmt.Errorf("scan signal TP hit: %w", err)
		}

		hits = append(hits, hit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate signal TP hits: %w", err)
	}

	return hits, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func insertSignal(ctx context.Context, q queryRower, signal *model.Signal) error {
	targetsJSON, rawJSON, err := marshalSignalJSON(signal)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO signals (
			id,
			symbol,
			chat_id,
			direction,
			zone,
			zone_low,
			zone_high,
			take_profit,
			take_profit_targets,
			hit_tp_count,
			total_pips,
			status,
			close_reason,
			closed_by_signal_id,
			closed_at,
			raw_payload
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,
			$10,$11,$12,$13,$14,$15,$16::jsonb
		)
		RETURNING created_at, updated_at
	`

	err = q.QueryRow(
		ctx,
		query,
		signal.ID,
		signal.Symbol,
		signal.ChatID,
		string(signal.Direction),
		signal.Zone,
		floatPtrArg(signal.ZoneLow),
		floatPtrArg(signal.ZoneHigh),
		signal.TakeProfit,
		targetsJSON,
		signal.HitTPCount,
		signal.TotalPips,
		string(signal.Status),
		nullableString(signal.CloseReason),
		uuidPtrArg(signal.ClosedBySignalID),
		signal.ClosedAt,
		rawJSON,
	).Scan(&signal.CreatedAt, &signal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert signal: %w", err)
	}

	return nil
}

func marshalSignalJSON(signal *model.Signal) (string, string, error) {
	targets := signal.TakeProfitTargets
	if targets == nil {
		targets = []float64{}
	}

	targetsJSON, err := json.Marshal(targets)
	if err != nil {
		return "", "", fmt.Errorf("marshal take_profit_targets: %w", err)
	}

	rawJSON := string(normalizeRaw(signal.RawPayload))

	return string(targetsJSON), rawJSON, nil
}

func scanSignal(row rowScanner) (*model.Signal, error) {
	var signal model.Signal
	var direction string
	var status string
	var zoneLow *float64
	var zoneHigh *float64
	var targetsRaw string
	var rawRaw string

	err := row.Scan(
		&signal.ID,
		&signal.Symbol,
		&signal.ChatID,
		&direction,
		&signal.Zone,
		&zoneLow,
		&zoneHigh,
		&signal.TakeProfit,
		&targetsRaw,
		&signal.HitTPCount,
		&signal.TotalPips,
		&status,
		&signal.CloseReason,
		&signal.ClosedBySignalID,
		&signal.ClosedAt,
		&rawRaw,
		&signal.CreatedAt,
		&signal.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	signal.Direction = model.Direction(direction)
	signal.Status = model.Status(status)
	signal.ZoneLow = zoneLow
	signal.ZoneHigh = zoneHigh

	signal.TakeProfitTargets = make([]float64, 0)
	if targetsRaw != "" {
		if err := json.Unmarshal([]byte(targetsRaw), &signal.TakeProfitTargets); err != nil {
			return nil, fmt.Errorf("decode take_profit_targets: %w", err)
		}
	}

	if rawRaw != "" {
		signal.RawPayload = json.RawMessage(rawRaw)
	}

	return &signal, nil
}

func normalizeRaw(raw []byte) []byte {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return []byte("{}")
	}

	return []byte(trimmed)
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}

	return *value
}

func floatPtrArg(value *float64) any {
	if value == nil {
		return nil
	}

	return *value
}

func uuidPtrArg(value *uuid.UUID) any {
	if value == nil {
		return nil
	}

	return *value
}
