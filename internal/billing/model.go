package billing

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("pembayaran tidak ditemukan")
	ErrInvalid  = errors.New("input tidak valid")
	ErrConflict = errors.New("status pembayaran tidak valid")
)

type Payment struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	UserEmail    string     `json:"user_email,omitempty"`
	MT5AccountID uuid.UUID  `json:"mt5_account_id"`
	AccountLabel string     `json:"account_label,omitempty"`
	Months       int        `json:"months"`
	Amount       float64    `json:"amount"`
	HasProof     bool       `json:"has_proof"`
	Status       string     `json:"status"`
	AdminNote    string     `json:"admin_note,omitempty"`
	ReviewedBy   *string    `json:"reviewed_by,omitempty"`
	ReviewedAt   *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}
