package repository

import (
	"context"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

type AccountRepository interface {
	Create(ctx context.Context, account *model.Account) error
	FindByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*model.Account, error)
	// FindByIDAnyOwner is FindByID without the ownership filter. It is only
	// for admin-driven flows that already checked the caller's role.
	FindByIDAnyOwner(ctx context.Context, id uuid.UUID) (*model.Account, error)
	FindAllByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Account, error)
	FindAll(ctx context.Context) ([]*model.Account, error)
	Update(ctx context.Context, account *model.Account) error
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) (bool, error)
}

var _ AccountRepository = (*postgresAccountRepository)(nil)
