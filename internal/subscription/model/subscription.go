package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// SubscriptionSource describes how a channel subscription was granted.
type SubscriptionSource string

const (
	// SubscriptionSourceRedeem: the member redeemed a code.
	SubscriptionSourceRedeem SubscriptionSource = "redeem"
	// SubscriptionSourceAdminAssign: an admin granted the subscription directly.
	SubscriptionSourceAdminAssign SubscriptionSource = "admin_assign"
)

// Subscription is a grant of a channel to a user. Revoking sets RevokedAt
// instead of deleting the row so the history stays intact.
type Subscription struct {
	ID        uuid.UUID          `json:"id"`
	UserID    uuid.UUID          `json:"user_id"`
	ChannelID uuid.UUID          `json:"channel_id"`
	Source    SubscriptionSource `json:"source"`
	CodeID    *uuid.UUID         `json:"code_id,omitempty"`
	StartsAt  time.Time          `json:"starts_at"`
	ExpiresAt *time.Time         `json:"expires_at,omitempty"`
	RevokedAt *time.Time         `json:"revoked_at,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
}

// SubscriptionWithChannel pairs a subscription with its channel for read APIs.
type SubscriptionWithChannel struct {
	Subscription
	ChannelName string  `json:"channel_name"`
	ChannelSlug string  `json:"channel_slug"`
	TelegramID  *string `json:"telegram_id,omitempty"`
}

// Code is an access code for a channel. MaxUses 0 means unlimited.
type Code struct {
	ID        uuid.UUID  `json:"id"`
	ChannelID uuid.UUID  `json:"channel_id"`
	Code      string     `json:"code"`
	CreatedBy uuid.UUID  `json:"created_by"`
	UserID    *uuid.UUID `json:"user_id,omitempty"`
	MaxUses   int        `json:"max_uses"`
	UsesCount int        `json:"uses_count"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// Domain errors returned by the subscription layer.
var (
	ErrCodeNotFound              = errors.New("subscription code not found")
	ErrCodeExpired               = errors.New("subscription code has expired")
	ErrCodeRevoked               = errors.New("subscription code has been revoked")
	ErrCodeNotForUser            = errors.New("subscription code is not valid for this member")
	ErrCodeExhausted             = errors.New("subscription code has no uses left")
	ErrChannelInactive           = errors.New("channel is not active")
	ErrUserNotFound              = errors.New("member not found")
	ErrSubscriptionNotFound      = errors.New("subscription not found")
	ErrSubscriptionAlreadyActive = errors.New("member already has an active subscription to this channel")
	ErrInvalidCode               = errors.New("code is required")
	ErrInvalidMaxUses            = errors.New("max_uses cannot be negative")
	ErrInvalidExpiry             = errors.New("expires_at must be in the future")
	ErrDuplicateCode             = errors.New("another code with the same value already exists")
)
