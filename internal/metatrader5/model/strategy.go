package model

import (
	"time"

	"github.com/google/uuid"
)

type TPMode string

const (
	TPModePips       TPMode = "pips"
	TPModePercentage TPMode = "percentage"
	TPModeIndex      TPMode = "index_tp"
)

type SLMode string

const (
	SLModePips       SLMode = "pips"
	SLModePercentage SLMode = "percentage"
)

type Direction string

const (
	DirectionLong  Direction = "long"
	DirectionShort Direction = "short"
	DirectionBoth  Direction = "both"
)

type Strategy struct {
	ID          uuid.UUID        `json:"id"`
	AccountID   uuid.UUID        `json:"account_id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	Symbols     []StrategySymbol `json:"symbols"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type StrategySymbol struct {
	ID           uuid.UUID `json:"id"`
	StrategyID   uuid.UUID `json:"strategy_id"`
	Symbol       string    `json:"symbol"`
	BrokerSymbol string    `json:"broker_symbol"`
	Enabled      bool      `json:"enabled"`
	Direction    Direction `json:"direction"`
	Lot          float64   `json:"lot"`
	TPMode       *TPMode   `json:"tp_mode"`
	TPValue      *float64  `json:"tp_value"`
	SLMode       *SLMode   `json:"sl_mode"`
	SLValue      *float64  `json:"sl_value"`
}
