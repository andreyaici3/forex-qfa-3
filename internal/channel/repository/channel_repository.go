package repository

import (
	"context"

	"github.com/andreyaici3/forex-qfa-3/internal/channel/model"
	"github.com/google/uuid"
)

type ChannelRepository interface {
	Create(ctx context.Context, channel *model.Channel) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Channel, error)
	FindAll(ctx context.Context, limit, offset int) ([]*model.Channel, error)
	Update(ctx context.Context, channel *model.Channel) error
	Delete(ctx context.Context, id uuid.UUID) (bool, error)
}

var _ ChannelRepository = (*postgresChannelRepository)(nil)
