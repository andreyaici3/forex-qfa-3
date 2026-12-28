package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	channelmodel "github.com/andreyaici3/forex-qfa-3/internal/channel/model"
	"github.com/andreyaici3/forex-qfa-3/internal/subscription/model"
	"github.com/andreyaici3/forex-qfa-3/internal/subscription/repository"
	"github.com/google/uuid"
)

const (
	// maxCodeLength bounds the generated code length (groups included).
	maxCodeLength = 32
	// defaultCodeLength is the number of characters in a generated code.
	defaultCodeLength = 16
	// defaultMaxUses is applied when the admin does not pass max_uses.
	defaultMaxUses = 1
	// codeAttempts caps regeneration on an accidental code collision.
	codeAttempts = 5
)

var (
	ErrInvalidCode               = model.ErrInvalidCode
	ErrInvalidMaxUses            = model.ErrInvalidMaxUses
	ErrInvalidExpiry             = model.ErrInvalidExpiry
	ErrCodeNotFound              = model.ErrCodeNotFound
	ErrCodeExpired               = model.ErrCodeExpired
	ErrCodeRevoked               = model.ErrCodeRevoked
	ErrCodeNotForUser            = model.ErrCodeNotForUser
	ErrCodeExhausted             = model.ErrCodeExhausted
	ErrChannelInactive           = model.ErrChannelInactive
	ErrUserNotFound              = model.ErrUserNotFound
	ErrSubscriptionNotFound      = model.ErrSubscriptionNotFound
	ErrSubscriptionAlreadyActive = model.ErrSubscriptionAlreadyActive
	ErrDuplicateCode             = model.ErrDuplicateCode
)

// ChannelUseCase is the part of the channel service the subscription flow needs.
type ChannelUseCase interface {
	Get(ctx context.Context, id uuid.UUID) (*channelmodel.Channel, error)
}

// UserUseCase is the part of the auth service the subscription flow needs.
type UserUseCase interface {
	FindByID(ctx context.Context, id uuid.UUID) (bool, error)
}

// codeGenerator produces a fresh, human-typable code.
type codeGenerator func() (string, error)

// SubscriptionService holds the business rules for codes and subscriptions.
type SubscriptionService struct {
	codes         repository.CodeRepository
	subscriptions repository.SubscriptionRepository
	channels      ChannelUseCase
	users         UserUseCase
	generate      codeGenerator
	now           func() time.Time
}

// NewSubscriptionService wires the subscription use cases.
func NewSubscriptionService(
	codes repository.CodeRepository,
	subscriptions repository.SubscriptionRepository,
	channels ChannelUseCase,
	users UserUseCase,
) *SubscriptionService {
	return &SubscriptionService{
		codes:         codes,
		subscriptions: subscriptions,
		channels:      channels,
		users:         users,
		generate:      generateCode,
		now:           time.Now,
	}
}

// CodeInput is the admin payload for creating a code.
type CodeInput struct {
	ChannelID uuid.UUID
	UserID    *uuid.UUID // nil = redeemable by any member
	MaxUses   int        // 0 = unlimited, 1 = single use (default)
	ExpiresAt *time.Time
}

// CreateCode validates and stores a new access code.
func (s *SubscriptionService) CreateCode(
	ctx context.Context,
	adminID uuid.UUID,
	input CodeInput,
) (*model.Code, error) {
	if input.ChannelID == uuid.Nil {
		return nil, ErrChannelInactive
	}

	if input.MaxUses < 0 {
		return nil, ErrInvalidMaxUses
	}

	if input.ExpiresAt != nil && !input.ExpiresAt.After(s.now()) {
		return nil, ErrInvalidExpiry
	}

	if input.UserID != nil {
		if ok, err := s.users.FindByID(ctx, *input.UserID); err != nil || !ok {
			return nil, ErrUserNotFound
		}
	}

	maxUses := input.MaxUses
	if maxUses == 0 && input.UserID == nil {
		// Unlimited codes are explicit; the default stays single-use.
		maxUses = defaultMaxUses
	}

	for attempt := 0; attempt < codeAttempts; attempt++ {
		value, err := s.generate()
		if err != nil {
			return nil, fmt.Errorf("generate code: %w", err)
		}

		code := &model.Code{
			ChannelID: input.ChannelID,
			Code:      value,
			CreatedBy: adminID,
			UserID:    input.UserID,
			MaxUses:   maxUses,
			ExpiresAt: input.ExpiresAt,
		}

		if err := s.codes.Create(ctx, code); err != nil {
			if errors.Is(err, ErrDuplicateCode) {
				continue
			}

			return nil, err
		}

		return code, nil
	}

	return nil, ErrDuplicateCode
}

// ListCodes returns every code for a channel, newest first.
func (s *SubscriptionService) ListCodes(ctx context.Context, channelID uuid.UUID) ([]*model.Code, error) {
	if _, err := s.channels.Get(ctx, channelID); err != nil {
		return nil, err
	}

	codes, err := s.codes.FindByChannel(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("list codes: %w", err)
	}

	return codes, nil
}

// RevokeCode marks a code as revoked.
func (s *SubscriptionService) RevokeCode(ctx context.Context, id uuid.UUID) error {
	code, err := s.codes.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("load code: %w", err)
	}

	if code == nil {
		return ErrCodeNotFound
	}

	revoked, err := s.codes.Revoke(ctx, id)
	if err != nil {
		return fmt.Errorf("revoke code: %w", err)
	}

	if !revoked {
		return ErrCodeNotFound
	}

	return nil
}

// Redeem consumes a code and subscribes the caller to its channel.
func (s *SubscriptionService) Redeem(ctx context.Context, codeText string, userID uuid.UUID) (*model.Subscription, error) {
	trimmed := strings.TrimSpace(codeText)
	if trimmed == "" {
		return nil, ErrInvalidCode
	}

	subscription, err := s.subscriptions.Redeem(ctx, trimmed, userID, s.now())
	if err != nil {
		return nil, err
	}

	return subscription, nil
}

// Assign grants a channel directly to a member without a code.
func (s *SubscriptionService) Assign(
	ctx context.Context,
	channelID, userID uuid.UUID,
	expiresAt *time.Time,
) (*model.Subscription, error) {
	if ok, err := s.users.FindByID(ctx, userID); err != nil || !ok {
		return nil, ErrUserNotFound
	}

	if _, err := s.channels.Get(ctx, channelID); err != nil {
		return nil, err
	}

	if expiresAt != nil && !expiresAt.After(s.now()) {
		return nil, ErrInvalidExpiry
	}

	subscription, err := s.subscriptions.Assign(
		ctx,
		userID,
		channelID,
		model.SubscriptionSourceAdminAssign,
		nil,
		expiresAt,
		s.now(),
	)
	if err != nil {
		return nil, err
	}

	return subscription, nil
}

// Revoke ends an active subscription.
func (s *SubscriptionService) Revoke(ctx context.Context, userID, channelID uuid.UUID) error {
	revoked, err := s.subscriptions.Revoke(ctx, userID, channelID)
	if err != nil {
		return fmt.Errorf("revoke subscription: %w", err)
	}

	if !revoked {
		return ErrSubscriptionNotFound
	}

	return nil
}

// ListSubscriptions returns the channels a user is currently subscribed to.
func (s *SubscriptionService) ListSubscriptions(ctx context.Context, userID uuid.UUID) ([]*model.SubscriptionWithChannel, error) {
	subscriptions, err := s.subscriptions.FindActiveByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}

	return subscriptions, nil
}

// ListChannelSubscriptions returns everyone currently subscribed to a channel.
func (s *SubscriptionService) ListChannelSubscriptions(ctx context.Context, channelID uuid.UUID) ([]*model.SubscriptionWithChannel, error) {
	subscriptions, err := s.subscriptions.FindActiveByChannel(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("list channel subscriptions: %w", err)
	}

	return subscriptions, nil
}

// generateCode builds a grouped code from an unambiguous alphabet (no 0/O/1/I).
func generateCode() (string, error) {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	buf := make([]byte, defaultCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}

	var sb strings.Builder
	sb.Grow(defaultCodeLength + 3*(defaultCodeLength/4))

	for i, b := range buf {
		if i > 0 && i%4 == 0 {
			sb.WriteByte('-')
		}

		sb.WriteByte(charset[int(b)%len(charset)])
	}

	return sb.String(), nil
}

const groupSeparator = '-'
