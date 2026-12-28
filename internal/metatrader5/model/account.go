package model

import (
	"time"

	"github.com/google/uuid"
)

type AccountType string

const (
	AccountTypeDemo AccountType = "demo"
	AccountTypeLive AccountType = "live"
)

type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyIDR Currency = "IDR"
	CurrencyUSC Currency = "USC"
)

type Account struct {
	ID                uuid.UUID   `json:"id"`
	UserID            uuid.UUID   `json:"-"`
	Name              string      `json:"name"`
	Login             string      `json:"login"`
	PasswordEncrypted string      `json:"-"`
	Server            string      `json:"server"`
	Broker            string      `json:"broker"`
	AccountType       AccountType `json:"account_type"`
	Currency          Currency    `json:"currency" enums:"USD,IDR,USC"`
	ExpiresAt         *time.Time  `json:"expires_at"`
	IsActive          bool        `json:"is_active"`
	HasMT5Password    bool        `json:"has_mt5_password"`
	UserEmail         string      `json:"user_email,omitempty"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}
