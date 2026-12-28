package repository

import (
	"context"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/subscription/model"
	"github.com/google/uuid"
)

// CodeRepository persists access codes.
type CodeRepository interface {
	Create(ctx context.Context, code *model.Code) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Code, error)
	FindByChannel(ctx context.Context, channelID uuid.UUID) ([]*model.Code, error)
	Revoke(ctx context.Context, id uuid.UUID) (bool, error)
}

// SubscriptionRepository persists channel subscriptions.
type SubscriptionRepository interface {
	Redeem(ctx context.Context, codeText string, userID uuid.UUID, now time.Time) (*model.Subscription, error)
	Assign(ctx context.Context, userID, channelID uuid.UUID, source model.SubscriptionSource, codeID *uuid.UUID, expiresAt *time.Time, now time.Time) (*model.Subscription, error)
	Revoke(ctx context.Context, userID, channelID uuid.UUID) (bool, error)
	FindActiveByUser(ctx context.Context, userID uuid.UUID) ([]*model.SubscriptionWithChannel, error)
	FindActiveByChannel(ctx context.Context, channelID uuid.UUID) ([]*model.SubscriptionWithChannel, error)
}

// CodeRepository error sentinels used by the postgres implementation.
var ErrCodeNotFound = model.ErrCodeNotFound

var (
	_ CodeRepository         = (*postgresCodeRepository)(nil)
	_ SubscriptionRepository = (*postgresSubscriptionRepository)(nil)
)
