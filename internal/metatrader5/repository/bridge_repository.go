package repository

import (
	"context"
	"errors"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

// ErrHostPortTaken is returned when another bridge already uses the same
// host and port combination.
var ErrHostPortTaken = errors.New("bridge host and port already in use")

type BridgeRepository interface {
	Create(ctx context.Context, bridge *model.Bridge) error
	FindByAccountID(ctx context.Context, accountID uuid.UUID) (*model.Bridge, error)
	FindByHostPort(ctx context.Context, host string, port int, excludeAccountID *uuid.UUID) (*model.Bridge, error)
	ListAll(ctx context.Context) ([]*model.Bridge, error)
	Update(ctx context.Context, bridge *model.Bridge) error
	Delete(ctx context.Context, accountID uuid.UUID) (bool, error)
}

var _ BridgeRepository = (*postgresBridgeRepository)(nil)
