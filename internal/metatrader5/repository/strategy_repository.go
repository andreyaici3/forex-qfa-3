package repository

import (
	"context"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

type StrategyRepository interface {
	Create(ctx context.Context, userID uuid.UUID, strategy *model.Strategy) error
	FindByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*model.Strategy, error)
	FindAllByAccountID(ctx context.Context, userID uuid.UUID, accountID uuid.UUID) ([]*model.Strategy, error)
	Update(ctx context.Context, userID uuid.UUID, strategy *model.Strategy) error
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) (bool, error)
	FindEligibleBySymbol(ctx context.Context, symbol string) ([]*model.Strategy, error)
	FindByIDUnscoped(ctx context.Context, id uuid.UUID) (*model.Strategy, error)
}

var _ StrategyRepository = (*postgresStrategyRepository)(nil)
