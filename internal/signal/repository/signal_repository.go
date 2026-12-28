package repository

import (
	"context"

	"github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/google/uuid"
)

type ListFilter struct {
	Status string
	Symbol string
	ChatID string
	Limit  int
}

type SignalRepository interface {
	FindActive(ctx context.Context, chatID string, symbol string) (*model.Signal, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Signal, error)
	List(ctx context.Context, filter ListFilter) ([]*model.Signal, error)
	Create(ctx context.Context, signal *model.Signal) error
	UpdateEntry(ctx context.Context, signal *model.Signal) error
	CloseAndCreate(ctx context.Context, previous *model.Signal, next *model.Signal) error
	RecordTPHit(ctx context.Context, signalID uuid.UUID, direction model.Direction, tpIndex *int, hitTP string, pips *float64, rawPayload []byte) (*model.SignalTPHit, bool, error)
	ListHits(ctx context.Context, signalID uuid.UUID) ([]*model.SignalTPHit, error)
}

var _ SignalRepository = (*postgresSignalRepository)(nil)
