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
	AddSymbol(ctx context.Context, userID uuid.UUID, strategyID uuid.UUID, symbol *model.StrategySymbol) error
	DeleteSymbol(ctx context.Context, userID uuid.UUID, strategyID uuid.UUID, symbolID uuid.UUID) (bool, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) (bool, error)
}

var _ StrategyRepository = (*postgresStrategyRepository)(nil)
