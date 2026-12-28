package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const accountColumns = `
	id,
	user_id,
	name,
	login,
	password_encrypted,
	server,
	broker,
	account_type,
	currency,
	expires_at,
	created_at,
	updated_at
`

type postgresAccountRepository struct {
	db *pgxpool.Pool
}

func NewPostgresAccountRepository(db *pgxpool.Pool) *postgresAccountRepository {
	return &postgresAccountRepository{
		db: db,
	}
}

func (r *postgresAccountRepository) Create(ctx context.Context, account *model.Account) error {
	query := `
		INSERT INTO metatrader_accounts (
			user_id,
			name,
			login,
			password_encrypted,
			server,
			broker,
			account_type,
			currency,
			expires_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		account.UserID,
		account.Name,
		account.Login,
		account.PasswordEncrypted,
		account.Server,
		account.Broker,
		account.AccountType,
		account.Currency,
		account.ExpiresAt,
	).Scan(
		&account.ID,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}

	return nil
}

func (r *postgresAccountRepository) FindByID(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Account, error) {
	query := `
		SELECT ` + accountColumns + `
		FROM metatrader_accounts
		WHERE
			user_id = $1
			AND id = $2
	`

	account, err := scanAccount(r.db.QueryRow(ctx, query, userID, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find account by ID: %w", err)
	}

	return account, nil
}

func (r *postgresAccountRepository) FindByIDAnyOwner(
	ctx context.Context,
	id uuid.UUID,
) (*model.Account, error) {
	query := `
		SELECT ` + accountColumns + `
		FROM metatrader_accounts
		WHERE id = $1
	`

	account, err := scanAccount(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("find account by ID: %w", err)
	}

	return account, nil
}

func (r *postgresAccountRepository) FindAllByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]*model.Account, error) {
	query := `
		SELECT ` + accountColumns + `
		FROM metatrader_accounts
		WHERE user_id = $1
		ORDER BY created_at DESC, id ASC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("find accounts by user ID: %w", err)
	}
	defer rows.Close()

	accounts := make([]*model.Account, 0)

	for rows.Next() {
		account, err := scanAccount(rows)
		if err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}

		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate accounts: %w", err)
	}

	return accounts, nil
}

func (r *postgresAccountRepository) FindAll(
	ctx context.Context,
) ([]*model.Account, error) {
	query := `
		SELECT
			a.id, a.user_id, a.name, a.login, a.password_encrypted,
			a.server, a.broker, a.account_type, a.currency, a.expires_at,
			a.created_at, a.updated_at, COALESCE(u.email, '')
		FROM metatrader_accounts a
		LEFT JOIN users u ON u.id = a.user_id
		ORDER BY a.created_at DESC, a.id ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("find all accounts: %w", err)
	}
	defer rows.Close()

	accounts := make([]*model.Account, 0)

	for rows.Next() {
		var account model.Account
		var expiresAt *time.Time
		if err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.Name,
			&account.Login,
			&account.PasswordEncrypted,
			&account.Server,
			&account.Broker,
			&account.AccountType,
			&account.Currency,
			&expiresAt,
			&account.CreatedAt,
			&account.UpdatedAt,
			&account.UserEmail,
		); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		account.ExpiresAt = expiresAt

		accounts = append(accounts, &account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate accounts: %w", err)
	}

	return accounts, nil
}

func (r *postgresAccountRepository) Update(
	ctx context.Context,
	account *model.Account,
) error {
	query := `
		UPDATE metatrader_accounts
		SET
			name = $1,
			login = $2,
			password_encrypted = $3,
			server = $4,
			broker = $5,
			account_type = $6,
			currency = $7,
			expires_at = $8,
			updated_at = NOW()
		WHERE
			id = $9
			AND user_id = $10
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		account.Name,
		account.Login,
		account.PasswordEncrypted,
		account.Server,
		account.Broker,
		account.AccountType,
		account.Currency,
		account.ExpiresAt,
		account.ID,
		account.UserID,
	).Scan(
		&account.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("update account: %w", err)
	}

	return nil
}

func (r *postgresAccountRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (bool, error) {
	tag, err := r.db.Exec(
		ctx,
		`DELETE FROM metatrader_accounts WHERE id = $1 AND user_id = $2`,
		id,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("delete account: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAccount(row rowScanner) (*model.Account, error) {
	var account model.Account
	var expiresAt *time.Time

	err := row.Scan(
		&account.ID,
		&account.UserID,
		&account.Name,
		&account.Login,
		&account.PasswordEncrypted,
		&account.Server,
		&account.Broker,
		&account.AccountType,
		&account.Currency,
		&expiresAt,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	account.ExpiresAt = expiresAt

	return &account, nil
}
