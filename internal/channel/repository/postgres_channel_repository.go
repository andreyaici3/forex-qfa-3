package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreyaici3/forex-qfa-3/internal/channel/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const channelColumns = `
	id,
	name,
	slug,
	description,
	telegram_id,
	is_active,
	created_by,
	created_at,
	updated_at
`

type postgresChannelRepository struct {
	db *pgxpool.Pool
}

func NewPostgresChannelRepository(db *pgxpool.Pool) *postgresChannelRepository {
	return &postgresChannelRepository{
		db: db,
	}
}

func (r *postgresChannelRepository) Create(
	ctx context.Context,
	channel *model.Channel,
) error {
	query := `
		INSERT INTO channels (
			name,
			slug,
			description,
			telegram_id,
			is_active,
			created_by
		) VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		channel.Name,
		channel.Slug,
		channel.Description,
		channel.TelegramID,
		channel.IsActive,
		channel.CreatedBy,
	).Scan(
		&channel.ID,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create channel: %w", err)
	}

	return nil
}

func (r *postgresChannelRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Channel, error) {
	query := `
		SELECT ` + channelColumns + `
		FROM channels
		WHERE id = $1
	`

	channel, err := scanChannel(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find channel by ID: %w", err)
	}

	return channel, nil
}

func (r *postgresChannelRepository) FindAll(
	ctx context.Context,
	limit, offset int,
) ([]*model.Channel, error) {
	query := `
		SELECT ` + channelColumns + `
		FROM channels
		ORDER BY created_at DESC, id ASC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("find all channels: %w", err)
	}
	defer rows.Close()

	channels := make([]*model.Channel, 0)

	for rows.Next() {
		channel, err := scanChannel(rows)
		if err != nil {
			return nil, fmt.Errorf("scan channel: %w", err)
		}

		channels = append(channels, channel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate channels: %w", err)
	}

	return channels, nil
}

func (r *postgresChannelRepository) Update(
	ctx context.Context,
	channel *model.Channel,
) error {
	query := `
		UPDATE channels
		SET
			name = $1,
			slug = $2,
			description = $3,
			telegram_id = $4,
			is_active = $5,
			updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		channel.Name,
		channel.Slug,
		channel.Description,
		channel.TelegramID,
		channel.IsActive,
		channel.ID,
	).Scan(
		&channel.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("update channel: %w", err)
	}

	return nil
}

func (r *postgresChannelRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM channels WHERE id = $1`,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("delete channel: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanChannel(row rowScanner) (*model.Channel, error) {
	var channel model.Channel

	err := row.Scan(
		&channel.ID,
		&channel.Name,
		&channel.Slug,
		&channel.Description,
		&channel.TelegramID,
		&channel.IsActive,
		&channel.CreatedBy,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &channel, nil
}
