package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/subscription/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const codeColumns = `
	id,
	channel_id,
	code,
	created_by,
	user_id,
	max_uses,
	uses_count,
	expires_at,
	revoked_at,
	created_at
`

const subscriptionColumns = `
	s.id,
	s.user_id,
	s.channel_id,
	s.source,
	s.code_id,
	s.starts_at,
	s.expires_at,
	s.revoked_at,
	s.created_at
`

type postgresCodeRepository struct {
	db *pgxpool.Pool
}

// NewPostgresCodeRepository returns a postgres-backed code repository.
func NewPostgresCodeRepository(db *pgxpool.Pool) *postgresCodeRepository {
	return &postgresCodeRepository{db: db}
}

type postgresSubscriptionRepository struct {
	db *pgxpool.Pool
}

// NewPostgresSubscriptionRepository returns a postgres-backed subscription repository.
func NewPostgresSubscriptionRepository(db *pgxpool.Pool) *postgresSubscriptionRepository {
	return &postgresSubscriptionRepository{db: db}
}

func (r *postgresCodeRepository) Create(ctx context.Context, code *model.Code) error {
	query := `
		INSERT INTO subscription_codes (
			channel_id, code, created_by, user_id, max_uses, expires_at
		) VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at, uses_count
	`

	err := r.db.QueryRow(
		ctx,
		query,
		code.ChannelID,
		code.Code,
		code.CreatedBy,
		code.UserID,
		code.MaxUses,
		code.ExpiresAt,
	).Scan(
		&code.ID,
		&code.CreatedAt,
		&code.UsesCount,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ErrDuplicateCode
		}

		return fmt.Errorf("create subscription code: %w", err)
	}

	return nil
}

func (r *postgresCodeRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Code, error) {
	code, err := scanCode(r.db.QueryRow(ctx, `
		SELECT `+codeColumns+`
		FROM subscription_codes
		WHERE id = $1
	`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find subscription code: %w", err)
	}

	return code, nil
}

func (r *postgresCodeRepository) FindByChannel(ctx context.Context, channelID uuid.UUID) ([]*model.Code, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+codeColumns+`
		FROM subscription_codes
		WHERE channel_id = $1
		ORDER BY created_at DESC, id DESC
	`, channelID)
	if err != nil {
		return nil, fmt.Errorf("find codes for channel: %w", err)
	}
	defer rows.Close()

	return scanCodes(rows)
}

func (r *postgresCodeRepository) Revoke(ctx context.Context, id uuid.UUID) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`UPDATE subscription_codes SET revoked_at = NOW(), updated_at = NOW() WHERE id = $1 AND revoked_at IS NULL`,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("revoke subscription code: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

// Redeem atomically claims one use of the code and creates the subscription.
// The row lock plus the unique active subscription constraint make concurrent
// redemptions of the same code safe: only one transaction wins.
func (r *postgresSubscriptionRepository) Redeem(
	ctx context.Context,
	codeText string,
	userID uuid.UUID,
	now time.Time,
) (*model.Subscription, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin redeem transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var codeID uuid.UUID
	var channelID uuid.UUID
	var ownerID *uuid.UUID
	var maxUses int
	var usesCount int
	var expiresAt *time.Time
	var revokedAt *time.Time

	err = tx.QueryRow(ctx, `
		SELECT id, channel_id, user_id, max_uses, uses_count, expires_at, revoked_at
		FROM subscription_codes
		WHERE UPPER(code) = UPPER($1)
		FOR UPDATE
	`, codeText).Scan(
		&codeID,
		&channelID,
		&ownerID,
		&maxUses,
		&usesCount,
		&expiresAt,
		&revokedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrCodeNotFound
		}

		return nil, fmt.Errorf("lock subscription code: %w", err)
	}

	if revokedAt != nil {
		return nil, model.ErrCodeRevoked
	}

	if expiresAt != nil && !expiresAt.After(now) {
		return nil, model.ErrCodeExpired
	}

	if ownerID != nil && *ownerID != userID {
		return nil, model.ErrCodeNotForUser
	}

	if maxUses > 0 && usesCount >= maxUses {
		return nil, model.ErrCodeExhausted
	}

	var isActive bool

	if err := tx.QueryRow(ctx, `SELECT is_active FROM channels WHERE id = $1`, channelID).Scan(&isActive); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrChannelInactive
		}

		return nil, fmt.Errorf("load channel: %w", err)
	}

	if !isActive {
		return nil, model.ErrChannelInactive
	}

	subscription := &model.Subscription{
		UserID:    userID,
		ChannelID: channelID,
		Source:    model.SubscriptionSourceRedeem,
		CodeID:    &codeID,
		StartsAt:  now,
	}

	if err := insertSubscription(ctx, tx, subscription); err != nil {
		return nil, err
	}

	if maxUses > 0 {
		if _, err := tx.Exec(
			ctx,
			`UPDATE subscription_codes SET uses_count = uses_count + 1, updated_at = NOW() WHERE id = $1`,
			codeID,
		); err != nil {
			return nil, fmt.Errorf("consume code use: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit redeem: %w", err)
	}

	return subscription, nil
}

// Assign grants a channel directly (admin_assign) without consuming a code use.
func (r *postgresSubscriptionRepository) Assign(
	ctx context.Context,
	userID, channelID uuid.UUID,
	source model.SubscriptionSource,
	codeID *uuid.UUID,
	expiresAt *time.Time,
	now time.Time,
) (*model.Subscription, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin assign transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var isActive bool

	if err := tx.QueryRow(ctx, `SELECT is_active FROM channels WHERE id = $1`, channelID).Scan(&isActive); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrChannelInactive
		}

		return nil, fmt.Errorf("load channel: %w", err)
	}

	if !isActive {
		return nil, model.ErrChannelInactive
	}

	subscription := &model.Subscription{
		UserID:    userID,
		ChannelID: channelID,
		Source:    source,
		CodeID:    codeID,
		StartsAt:  now,
		ExpiresAt: expiresAt,
	}

	if err := insertSubscription(ctx, tx, subscription); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit assign: %w", err)
	}

	return subscription, nil
}

func insertSubscription(ctx context.Context, tx pgx.Tx, subscription *model.Subscription) error {
	query := `
		INSERT INTO channel_subscriptions (
			user_id, channel_id, source, code_id, starts_at, expires_at
		) VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, revoked_at, created_at
	`

	err := tx.QueryRow(
		ctx,
		query,
		subscription.UserID,
		subscription.ChannelID,
		subscription.Source,
		subscription.CodeID,
		subscription.StartsAt,
		subscription.ExpiresAt,
	).Scan(
		&subscription.ID,
		&subscription.RevokedAt,
		&subscription.CreatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ErrSubscriptionAlreadyActive
		}

		return fmt.Errorf("create subscription: %w", err)
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *postgresSubscriptionRepository) Revoke(ctx context.Context, userID, channelID uuid.UUID) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`UPDATE channel_subscriptions
		SET revoked_at = NOW(), updated_at = NOW()
		WHERE user_id = $1 AND channel_id = $2 AND revoked_at IS NULL`,
		userID,
		channelID,
	)
	if err != nil {
		return false, fmt.Errorf("revoke subscription: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func (r *postgresSubscriptionRepository) FindActiveByUser(ctx context.Context, userID uuid.UUID) ([]*model.SubscriptionWithChannel, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+subscriptionColumns+`,
			c.name, c.slug, c.telegram_id
		FROM channel_subscriptions s
		JOIN channels c ON c.id = s.channel_id
		WHERE s.user_id = $1 AND s.revoked_at IS NULL
		ORDER BY s.created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("find active subscriptions: %w", err)
	}
	defer rows.Close()

	return scanSubscriptionsWithChannel(rows)
}

func (r *postgresSubscriptionRepository) FindActiveByChannel(ctx context.Context, channelID uuid.UUID) ([]*model.SubscriptionWithChannel, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+subscriptionColumns+`,
			c.name, c.slug, c.telegram_id
		FROM channel_subscriptions s
		JOIN channels c ON c.id = s.channel_id
		WHERE s.channel_id = $1 AND s.revoked_at IS NULL
		ORDER BY s.created_at DESC
	`, channelID)
	if err != nil {
		return nil, fmt.Errorf("find channel subscriptions: %w", err)
	}
	defer rows.Close()

	return scanSubscriptionsWithChannel(rows)
}

type rowScanner interface {
	Scan(dest ...any) error
}

type rowsScanner interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanCode(row rowScanner) (*model.Code, error) {
	var code model.Code

	err := row.Scan(
		&code.ID,
		&code.ChannelID,
		&code.Code,
		&code.CreatedBy,
		&code.UserID,
		&code.MaxUses,
		&code.UsesCount,
		&code.ExpiresAt,
		&code.RevokedAt,
		&code.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &code, nil
}

func scanCodes(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]*model.Code, error) {
	codes := make([]*model.Code, 0)

	for rows.Next() {
		var code model.Code

		if err := rows.Scan(
			&code.ID,
			&code.ChannelID,
			&code.Code,
			&code.CreatedBy,
			&code.UserID,
			&code.MaxUses,
			&code.UsesCount,
			&code.ExpiresAt,
			&code.RevokedAt,
			&code.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan code: %w", err)
		}

		codes = append(codes, &code)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate codes: %w", err)
	}

	return codes, nil
}

func scanSubscriptionsWithChannel(rows rowsScanner) ([]*model.SubscriptionWithChannel, error) {
	subscriptions := make([]*model.SubscriptionWithChannel, 0)

	for rows.Next() {
		item := &model.SubscriptionWithChannel{}

		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.ChannelID,
			&item.Source,
			&item.CodeID,
			&item.StartsAt,
			&item.ExpiresAt,
			&item.RevokedAt,
			&item.CreatedAt,
			&item.ChannelName,
			&item.ChannelSlug,
			&item.TelegramID,
		); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}

		subscriptions = append(subscriptions, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", err)
	}

	return subscriptions, nil
}
