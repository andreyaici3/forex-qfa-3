package model

import (
	"time"

	"github.com/google/uuid"
)

// Bridge is the MetaTrader 5 bridge instance attached to one account. An
// account owns at most one bridge. Secrets (API key, Telegram token, webhook
// secret) are stored encrypted and never serialized to API responses.
type Bridge struct {
	ID        uuid.UUID `json:"id"`
	AccountID uuid.UUID `json:"account_id"`

	Scheme string  `json:"scheme"`
	Host   string  `json:"host"`
	Path   *string `json:"path"`
	Port   int     `json:"port"`

	APIKeyEncrypted        string `json:"-"`
	HasAPIKey              bool   `json:"has_api_key"`
	HasNotifyTelegramToken bool   `json:"has_notify_telegram_token"`
	HasNotifyWebhookSecret bool   `json:"has_notify_webhook_secret"`

	TerminalPath *string `json:"terminal_path"`

	MT5Port                int    `json:"mt5_port"`
	DefaultMagic           int64  `json:"default_magic"`
	DefaultDeviationPoints int    `json:"default_deviation_points"`
	DefaultComment         string `json:"default_comment"`
	NotifyEnabled          bool   `json:"notify_enabled"`

	NotifyTelegramTokenEncrypted *string `json:"-"`
	NotifyTelegramChatID         *string `json:"notify_telegram_chat_id"`
	NotifyWebhookURL             *string `json:"notify_webhook_url"`
	NotifyWebhookSecretEncrypted *string `json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
