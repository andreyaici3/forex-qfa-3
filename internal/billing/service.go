package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) CreatePayment(
	ctx context.Context,
	userID, accountID uuid.UUID,
	months int,
	amount float64,
	proof []byte,
	proofMime string,
) (*Payment, error) {
	if months < 1 || months > 120 {
		return nil, fmt.Errorf("%w: months harus 1-120", ErrInvalid)
	}
	if amount <= 0 {
		return nil, fmt.Errorf("%w: amount harus lebih dari 0", ErrInvalid)
	}
	if len(proof) > 5<<20 {
		return nil, fmt.Errorf("%w: ukuran bukti melebihi 5MB", ErrInvalid)
	}
	var exists bool
	if err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM metatrader_accounts WHERE id = $1 AND user_id = $2)`,
		accountID, userID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("cek akun: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("%w: akun MT5 tidak ditemukan milik user", ErrNotFound)
	}
	var proofData any
	var proofType any
	if len(proof) > 0 {
		proofData = proof
		proofType = proofMime
	}
	var id uuid.UUID
	if err := s.db.QueryRow(ctx, `
		INSERT INTO payments (user_id, mt5_account_id, months, amount, proof_data, proof_mime, status)
		VALUES ($1,$2,$3,$4,$5,$6,'pending') RETURNING id`,
		userID, accountID, months, amount, proofData, proofType).Scan(&id); err != nil {
		return nil, fmt.Errorf("buat pembayaran: %w", err)
	}
	return s.GetPayment(ctx, id)
}

const paymentSelect = `
	SELECT p.id, p.user_id, u.email, p.mt5_account_id, a.name,
	       p.months, p.amount::float8, (p.proof_data IS NOT NULL) AS has_proof,
	       p.status, p.admin_note, p.reviewed_by, p.reviewed_at, p.created_at
	FROM payments p
	JOIN users u ON u.id = p.user_id
	JOIN metatrader_accounts a ON a.id = p.mt5_account_id`

type rowScanner interface{ Scan(dest ...any) error }

func scanPayment(row rowScanner) (*Payment, error) {
	var p Payment
	var note *string
	var reviewedBy *uuid.UUID
	if err := row.Scan(
		&p.ID, &p.UserID, &p.UserEmail, &p.MT5AccountID, &p.AccountLabel,
		&p.Months, &p.Amount, &p.HasProof, &p.Status, &note,
		&reviewedBy, &p.ReviewedAt, &p.CreatedAt,
	); err != nil {
		return nil, err
	}
	if note != nil {
		p.AdminNote = *note
	}
	if reviewedBy != nil {
		v := reviewedBy.String()
		p.ReviewedBy = &v
	}
	return &p, nil
}

func (s *Service) GetPayment(ctx context.Context, id uuid.UUID) (*Payment, error) {
	p, err := scanPayment(s.db.QueryRow(ctx, paymentSelect+` WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("ambil pembayaran: %w", err)
	}
	return p, nil
}

func (s *Service) ListPaymentsByUser(ctx context.Context, userID uuid.UUID) ([]*Payment, error) {
	rows, err := s.db.Query(ctx, paymentSelect+` WHERE p.user_id = $1 ORDER BY p.created_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, fmt.Errorf("list pembayaran user: %w", err)
	}
	defer rows.Close()
	return s.scanPayments(rows)
}

func (s *Service) ListPaymentsAdmin(ctx context.Context, status string) ([]*Payment, error) {
	query := paymentSelect
	args := []any{}
	if status != "" {
		switch status {
		case "pending", "approved", "rejected":
		default:
			return nil, fmt.Errorf("%w: status tidak valid", ErrInvalid)
		}
		args = append(args, status)
		query += ` WHERE p.status = $1`
	}
	query += ` ORDER BY p.created_at DESC LIMIT 200`
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list pembayaran admin: %w", err)
	}
	defer rows.Close()
	return s.scanPayments(rows)
}

func (s *Service) scanPayments(rows pgx.Rows) ([]*Payment, error) {
	out := make([]*Payment, 0)
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pembayaran: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Service) Proof(ctx context.Context, id uuid.UUID) ([]byte, string, error) {
	var data []byte
	var mime *string
	if err := s.db.QueryRow(ctx, `SELECT proof_data, proof_mime FROM payments WHERE id = $1`, id).Scan(&data, &mime); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrNotFound
		}
		return nil, "", fmt.Errorf("ambil bukti bayar: %w", err)
	}
	if len(data) == 0 {
		return nil, "", ErrNotFound
	}
	contentType := "application/octet-stream"
	if mime != nil && *mime != "" {
		contentType = *mime
	}
	return data, contentType, nil
}

// ApprovePayment menyetujui pembayaran dan memperpanjang lisensi akun MT5.
// Tidak ada pembuatan invite channel.
func (s *Service) ApprovePayment(ctx context.Context, paymentID, adminID uuid.UUID) (*Payment, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var accountID uuid.UUID
	var months int
	if err := tx.QueryRow(ctx, `
		SELECT status, mt5_account_id, months FROM payments WHERE id = $1 FOR UPDATE`, paymentID).
		Scan(&status, &accountID, &months); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("lock pembayaran: %w", err)
	}
	if status != "pending" {
		return nil, ErrConflict
	}
	if _, err := tx.Exec(ctx, `
		UPDATE payments SET status = 'approved', reviewed_by = $2, reviewed_at = NOW()
		WHERE id = $1`, paymentID, adminID); err != nil {
		return nil, fmt.Errorf("approve pembayaran: %w", err)
	}
	tag, err := tx.Exec(ctx, `
		UPDATE metatrader_accounts
		SET expires_at = GREATEST(COALESCE(expires_at, NOW()), NOW()) + make_interval(months => $2),
		    updated_at = NOW()
		WHERE id = $1`, accountID, months)
	if err != nil {
		return nil, fmt.Errorf("perpanjang lisensi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit approve: %w", err)
	}
	return s.GetPayment(ctx, paymentID)
}

func (s *Service) RejectPayment(ctx context.Context, paymentID, adminID uuid.UUID, reason string) (*Payment, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, fmt.Errorf("%w: alasan reject wajib diisi", ErrInvalid)
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE payments
		SET status = 'rejected', admin_note = $2, reviewed_by = $3, reviewed_at = NOW()
		WHERE id = $1 AND status = 'pending'`, paymentID, reason, adminID)
	if err != nil {
		return nil, fmt.Errorf("reject pembayaran: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if _, err := s.GetPayment(ctx, paymentID); err != nil {
			return nil, err
		}
		return nil, ErrConflict
	}
	return s.GetPayment(ctx, paymentID)
}
