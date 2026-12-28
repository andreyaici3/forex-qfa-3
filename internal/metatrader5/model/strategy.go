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

type ExitMode string

const (
	ExitModeTPSL     ExitMode = "tp_sl"
	ExitModeTrailing ExitMode = "trailing"
)

type TrailMode string

const (
	TrailModeDistance TrailMode = "distance"
	TrailModeStep     TrailMode = "step"
	TrailModeBEP      TrailMode = "bep"
)

type EntryMode string

const (
	EntryModeMarket  EntryMode = "market"
	EntryModePending EntryMode = "pending"
)

type EntryPriceRef string

const (
	EntryPriceZoneLow  EntryPriceRef = "zone_low"
	EntryPriceZoneHigh EntryPriceRef = "zone_high"
	EntryPriceZoneMid  EntryPriceRef = "zone_mid"
)

type TrailUnit string

const (
	TrailUnitPoints TrailUnit = "points"
	TrailUnitPips   TrailUnit = "pips"
)

// Strategy is the per-symbol execution configuration for one MetaTrader
// account. One account may only have one strategy per symbol.
type Strategy struct {
	ID                uuid.UUID      `json:"id"`
	AccountID         uuid.UUID      `json:"account_id"`
	Symbol            string         `json:"symbol"`
	BrokerSymbol      string         `json:"broker_symbol"`
	Enabled           bool           `json:"enabled"`
	Direction         Direction      `json:"direction"`
	Lot               float64        `json:"lot"`
	EntryMode         EntryMode      `json:"entry_mode" enums:"market,pending"`
	EntryPriceRef     *EntryPriceRef `json:"entry_price_ref"`
	MaxSlippagePoints *int           `json:"max_slippage_points"`
	ExitMode          ExitMode       `json:"exit_mode" enums:"tp_sl,trailing"`
	TPMode            *TPMode        `json:"tp_mode"`
	TPValue           *float64       `json:"tp_value"`
	SLMode            *SLMode        `json:"sl_mode"`
	SLValue           *float64       `json:"sl_value"`
	TrailMode         *TrailMode     `json:"trail_mode"`
	TrailUnit         *TrailUnit     `json:"trail_unit"`
	TrailDistance     *float64       `json:"trail_distance"`
	TrailStep         *float64       `json:"trail_step"`
	TrailActivation   *float64       `json:"trail_activation"`
	TrailFloor        *float64       `json:"trail_floor"`
	TrailBETarget     *float64       `json:"trail_be_target"`
	TrailBEOffset     *float64       `json:"trail_be_offset"`
	OppositeClose     bool           `json:"opposite_close"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}
