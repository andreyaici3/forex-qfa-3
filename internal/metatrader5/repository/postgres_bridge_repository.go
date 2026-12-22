package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const bridgeColumns = `
	id,
	account_id,
	host,
	path,
	port,
	api_key_encrypted,
	terminal_path,
	notify_telegram_token_encrypted,
	notify_telegram_chat_id,
	notify_webhook_url,
	notify_webhook_secret_encrypted,
	created_at,
	updated_at
`

const hostPortUniqueConstraint = "metatrader_bridges_host_port_unique"

const uniqueViolationCode = "23505"

type postgresBridgeRepository struct {
	db *pgxpool.Pool
}

func NewPostgresBridgeRepository(db *pgxpool.Pool) *postgresBridgeRepository {
	return &postgresBridgeRepository{
		db: db,
	}
}

func (r *postgresBridgeRepository) Create(ctx context.Context, bridge *model.Bridge) error {
	query := `
		INSERT INTO metatrader_bridges (
			account_id,
			host,
			path,
			port,
			api_key_encrypted,
			terminal_path,
			notify_telegram_token_encrypted,
			notify_telegram_chat_id,
			notify_webhook_url,
			notify_webhook_secret_encrypted
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		bridge.AccountID,
		bridge.Host,
		bridge.Path,
		bridge.Port,
		bridge.APIKeyEncrypted,
		bridge.TerminalPath,
		bridge.NotifyTelegramTokenEncrypted,
		bridge.NotifyTelegramChatID,
		bridge.NotifyWebhookURL,
		bridge.NotifyWebhookSecretEncrypted,
	).Scan(
		&bridge.ID,
		&bridge.CreatedAt,
		&bridge.UpdatedAt,
	)
	if err != nil {
		if isHostPortViolation(err) {
			return ErrHostPortTaken
		}

		return fmt.Errorf("create bridge: %w", err)
	}

	return nil
}

func (r *postgresBridgeRepository) FindByAccountID(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.Bridge, error) {
	query := `
		SELECT ` + bridgeColumns + `
		FROM metatrader_bridges
		WHERE account_id = $1
	`

	bridge, err := scanBridge(r.db.QueryRow(ctx, query, accountID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find bridge by account ID: %w", err)
	}

	return bridge, nil
}

// FindByHostPort returns the bridge already bound to host/port, if any. When
// excludeAccountID is set, that account's own bridge is ignored so an update
// can keep its current host and port.
func (r *postgresBridgeRepository) FindByHostPort(
	ctx context.Context,
	host string,
	port int,
	excludeAccountID *uuid.UUID,
) (*model.Bridge, error) {
	query := `
		SELECT ` + bridgeColumns + `
		FROM metatrader_bridges
		WHERE
			LOWER(host) = LOWER($1)
			AND port = $2
			AND ($3::uuid IS NULL OR account_id <> $3)
		LIMIT 1
	`

	bridge, err := scanBridge(r.db.QueryRow(ctx, query, host, port, excludeAccountID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find bridge by host and port: %w", err)
	}

	return bridge, nil
}

func (r *postgresBridgeRepository) Update(ctx context.Context, bridge *model.Bridge) error {
	query := `
		UPDATE metatrader_bridges
		SET
			host = $1,
			path = $2,
			port = $3,
			api_key_encrypted = $4,
			terminal_path = $5,
			notify_telegram_token_encrypted = $6,
			notify_telegram_chat_id = $7,
			notify_webhook_url = $8,
			notify_webhook_secret_encrypted = $9,
			updated_at = NOW()
		WHERE account_id = $10
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		bridge.Host,
		bridge.Path,
		bridge.Port,
		bridge.APIKeyEncrypted,
		bridge.TerminalPath,
		bridge.NotifyTelegramTokenEncrypted,
		bridge.NotifyTelegramChatID,
		bridge.NotifyWebhookURL,
		bridge.NotifyWebhookSecretEncrypted,
		bridge.AccountID,
	).Scan(
		&bridge.UpdatedAt,
	)
	if err != nil {
		if isHostPortViolation(err) {
			return ErrHostPortTaken
		}

		return fmt.Errorf("update bridge: %w", err)
	}

	return nil
}

func (r *postgresBridgeRepository) Delete(
	ctx context.Context,
	accountID uuid.UUID,
) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM metatrader_bridges WHERE account_id = $1`,
		accountID,
	)
	if err != nil {
		return false, fmt.Errorf("delete bridge: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func scanBridge(row rowScanner) (*model.Bridge, error) {
	var bridge model.Bridge

	err := row.Scan(
		&bridge.ID,
		&bridge.AccountID,
		&bridge.Host,
		&bridge.Path,
		&bridge.Port,
		&bridge.APIKeyEncrypted,
		&bridge.TerminalPath,
		&bridge.NotifyTelegramTokenEncrypted,
		&bridge.NotifyTelegramChatID,
		&bridge.NotifyWebhookURL,
		&bridge.NotifyWebhookSecretEncrypted,
		&bridge.CreatedAt,
		&bridge.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &bridge, nil
}

func isHostPortViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolationCode &&
		pgErr.ConstraintName == hostPortUniqueConstraint
}
