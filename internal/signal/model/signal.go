package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Direction string

const (
	DirectionBuy  Direction = "buy"
	DirectionSell Direction = "sell"
)

type Status string

const (
	StatusActive Status = "active"
	StatusClosed Status = "closed"
)

type Signal struct {
	ID                uuid.UUID       `json:"id"`
	Symbol            string          `json:"symbol"`
	ChatID            string          `json:"chat_id"`
	Direction         Direction       `json:"direction"`
	Zone              string          `json:"zone"`
	ZoneLow           *float64        `json:"zone_low"`
	ZoneHigh          *float64        `json:"zone_high"`
	TakeProfit        string          `json:"take_profit"`
	TakeProfitTargets []float64       `json:"take_profit_targets"`
	HitTPCount        int             `json:"hit_tp_count"`
	TotalPips         float64         `json:"total_pips"`
	Status            Status          `json:"status"`
	CloseReason       *string         `json:"close_reason"`
	ClosedBySignalID  *uuid.UUID      `json:"closed_by_signal_id"`
	ClosedAt          *time.Time      `json:"closed_at"`
	RawPayload        json.RawMessage `json:"raw_payload" swaggerignore:"true"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type SignalTPHit struct {
	ID         uuid.UUID       `json:"id"`
	SignalID   uuid.UUID       `json:"signal_id"`
	TPNumber   int             `json:"tp_number"`
	HitTP      string          `json:"hit_tp"`
	Pips       *float64        `json:"pips"`
	RawPayload json.RawMessage `json:"raw_payload" swaggerignore:"true"`
	CreatedAt  time.Time       `json:"created_at"`
}
