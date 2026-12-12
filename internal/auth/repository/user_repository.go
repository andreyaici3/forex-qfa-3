package repository

import (
	"context"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id string) (*model.User, error)
}
