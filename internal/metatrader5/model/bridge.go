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

	Host string  `json:"host"`
	Path *string `json:"path"`
	Port int     `json:"port"`

	APIKeyEncrypted string `json:"-"`

	TerminalPath *string `json:"terminal_path"`

	NotifyTelegramTokenEncrypted *string `json:"-"`
	NotifyTelegramChatID         *string `json:"notify_telegram_chat_id"`
	NotifyWebhookURL             *string `json:"notify_webhook_url"`
	NotifyWebhookSecretEncrypted *string `json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
