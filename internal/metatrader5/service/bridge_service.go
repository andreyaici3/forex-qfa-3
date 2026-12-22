package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrBridgeNotFound      = errors.New("metatrader bridge not found")
	ErrBridgeAlreadyExists = errors.New("metatrader bridge already exists for this account")
	ErrHostPortTaken       = errors.New("host and port already used by another account")

	ErrHostRequired = errors.New("host is required")
	ErrHostTooLong  = errors.New("host must not exceed 255 characters")
	ErrHostInvalid  = errors.New("host must not contain a scheme (http://, https://) or spaces")
	ErrPortInvalid  = errors.New("port must be between 1 and 65535")
	ErrPathTooLong  = errors.New("path must not exceed 255 characters")

	ErrSecretGeneration = errors.New("cannot generate bridge secret")
)

const (
	bridgeAPIKeyBytes = 32
	maxHostLength     = 255
	maxPathLength     = 255
)

type BridgeService struct {
	bridgeRepository  repository.BridgeRepository
	accountRepository repository.AccountRepository
	cipher            SecretCipher
}

func NewBridgeService(
	bridgeRepository repository.BridgeRepository,
	accountRepository repository.AccountRepository,
	cipher SecretCipher,
) *BridgeService {
	return &BridgeService{
		bridgeRepository:  bridgeRepository,
		accountRepository: accountRepository,
		cipher:            cipher,
	}
}

type BridgeInput struct {
	Host                 string
	Path                 *string
	Port                 int
	TerminalPath         *string
	NotifyTelegramToken  *string
	NotifyTelegramChatID *string
	NotifyWebhookURL     *string
	NotifyWebhookSecret  *string
}

type BridgeSecrets struct {
	APIKey string
}

// Create validates the connection settings, makes sure host/port is free,
// generates and encrypts the bridge API key, then persists the bridge.
func (s *BridgeService) Create(
	ctx context.Context,
	accountID uuid.UUID,
	input BridgeInput,
) (*model.Bridge, *BridgeSecrets, error) {
	account, err := s.findAccount(ctx, accountID)
	if err != nil {
		return nil, nil, err
	}

	_ = account

	existing, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, nil, fmt.Errorf("find bridge: %w", err)
	}

	if existing != nil {
		return nil, nil, ErrBridgeAlreadyExists
	}

	host, path, port, err := normalizeBridgeConnection(input.Host, input.Path, input.Port)
	if err != nil {
		return nil, nil, err
	}

	if err := s.ensureHostPortFree(ctx, host, port, nil); err != nil {
		return nil, nil, err
	}

	apiKey, apiKeyEncrypted, err := s.generateAPIKey()
	if err != nil {
		return nil, nil, err
	}

	bridge := &model.Bridge{
		AccountID:    accountID,
		Host:         host,
		Path:         path,
		Port:         port,
		TerminalPath: input.TerminalPath,
	}

	bridge.APIKeyEncrypted = apiKeyEncrypted

	encryptOptional := func(value *string) (*string, error) {
		if value == nil {
			return nil, nil
		}

		encrypted, err := s.cipher.Encrypt(*value)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrEncryption, err)
		}

		return &encrypted, nil
	}

	bridge.NotifyTelegramTokenEncrypted, err = encryptOptional(input.NotifyTelegramToken)
	if err != nil {
		return nil, nil, err
	}

	bridge.NotifyTelegramChatID = input.NotifyTelegramChatID

	bridge.NotifyWebhookURL = input.NotifyWebhookURL

	bridge.NotifyWebhookSecretEncrypted, err = encryptOptional(input.NotifyWebhookSecret)
	if err != nil {
		return nil, nil, err
	}

	if err := s.bridgeRepository.Create(ctx, bridge); err != nil {
		if errors.Is(err, repository.ErrHostPortTaken) {
			return nil, nil, ErrHostPortTaken
		}

		return nil, nil, fmt.Errorf("create bridge: %w", err)
	}

	return bridge, &BridgeSecrets{APIKey: apiKey}, nil
}

func (s *BridgeService) Get(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.Bridge, error) {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return nil, err
	}

	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("get bridge: %w", err)
	}

	if bridge == nil {
		return nil, ErrBridgeNotFound
	}

	return bridge, nil
}

func (s *BridgeService) Update(
	ctx context.Context,
	accountID uuid.UUID,
	input BridgeInput,
) (*model.Bridge, error) {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return nil, err
	}

	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("find bridge: %w", err)
	}

	if bridge == nil {
		return nil, ErrBridgeNotFound
	}

	host, path, port, err := normalizeBridgeConnection(input.Host, input.Path, input.Port)
	if err != nil {
		return nil, err
	}

	if err := s.ensureHostPortFree(ctx, host, port, &accountID); err != nil {
		return nil, err
	}

	bridge.Host = host
	bridge.Path = path
	bridge.Port = port
	bridge.TerminalPath = input.TerminalPath
	bridge.NotifyTelegramChatID = input.NotifyTelegramChatID
	bridge.NotifyWebhookURL = input.NotifyWebhookURL

	encryptOptional := func(value *string) (*string, error) {
		if value == nil {
			return nil, nil
		}

		encrypted, err := s.cipher.Encrypt(*value)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrEncryption, err)
		}

		return &encrypted, nil
	}

	if input.NotifyTelegramToken != nil {
		bridge.NotifyTelegramTokenEncrypted, err = encryptOptional(input.NotifyTelegramToken)
		if err != nil {
			return nil, err
		}
	}

	if input.NotifyWebhookSecret != nil {
		bridge.NotifyWebhookSecretEncrypted, err = encryptOptional(input.NotifyWebhookSecret)
		if err != nil {
			return nil, err
		}
	}

	if err := s.bridgeRepository.Update(ctx, bridge); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBridgeNotFound
		}

		if errors.Is(err, repository.ErrHostPortTaken) {
			return nil, ErrHostPortTaken
		}

		return nil, fmt.Errorf("update bridge: %w", err)
	}

	return bridge, nil
}

func (s *BridgeService) Delete(
	ctx context.Context,
	accountID uuid.UUID,
) error {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return err
	}

	deleted, err := s.bridgeRepository.Delete(ctx, accountID)
	if err != nil {
		return fmt.Errorf("delete bridge: %w", err)
	}

	if !deleted {
		return ErrBridgeNotFound
	}

	return nil
}

// RotateAPIKey replaces the bridge API key with a freshly generated one and
// returns the new plaintext key once.
func (s *BridgeService) RotateAPIKey(
	ctx context.Context,
	accountID uuid.UUID,
) (*BridgeSecrets, error) {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return nil, err
	}

	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("find bridge: %w", err)
	}

	if bridge == nil {
		return nil, ErrBridgeNotFound
	}

	apiKey, apiKeyEncrypted, err := s.generateAPIKey()
	if err != nil {
		return nil, err
	}

	bridge.APIKeyEncrypted = apiKeyEncrypted

	if err := s.bridgeRepository.Update(ctx, bridge); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBridgeNotFound
		}

		return nil, fmt.Errorf("rotate bridge api key: %w", err)
	}

	return &BridgeSecrets{APIKey: apiKey}, nil
}

// RenderEnv builds the bridge .env file. Login, server and password come from
// the stored account (password decrypted here); host, port, terminal path,
// API key and notification settings come from the bridge.
func (s *BridgeService) RenderEnv(
	ctx context.Context,
	accountID uuid.UUID,
) (string, error) {
	account, err := s.findAccount(ctx, accountID)
	if err != nil {
		return "", err
	}

	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return "", fmt.Errorf("find bridge: %w", err)
	}

	if bridge == nil {
		return "", ErrBridgeNotFound
	}

	password, err := s.cipher.Decrypt(account.PasswordEncrypted)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	apiKey, err := s.cipher.Decrypt(bridge.APIKeyEncrypted)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	telegramToken, err := s.decryptOptional(bridge.NotifyTelegramTokenEncrypted)
	if err != nil {
		return "", err
	}

	webhookSecret, err := s.decryptOptional(bridge.NotifyWebhookSecretEncrypted)
	if err != nil {
		return "", err
	}

	shortID := accountID.String()

	var b strings.Builder

	line := func(format string, args ...any) {
		fmt.Fprintf(&b, format+"\n", args...)
	}

	line("# Generated by forex-qfa for account %s", shortID)
	line("")
	line("# --- Server ---------------------------------------------------------------")
	line("# Bind address bridge (0.0.0.0 = semua interface). Host untuk komunikasi")
	line("# dari API disimpan di database, bukan di file ini.")
	line("MT5_HOST=0.0.0.0")
	line("MT5_PORT=%d", bridge.Port)
	line("")
	line("# --- MT5 ------------------------------------------------------------------")
	line("# Path ke terminal64.exe. Kosongkan untuk autodetect.")

	if bridge.TerminalPath != nil {
		line("MT5_TERMINAL_PATH=%s", *bridge.TerminalPath)
	} else {
		line("MT5_TERMINAL_PATH=")
	}

	line("")
	line("# Login otomatis dari akun tersimpan.")
	line("MT5_LOGIN=%s", account.Login)
	line("MT5_PASSWORD=%s", password)
	line("MT5_SERVER=%s", account.Server)
	line("")
	line("MT5_TIMEOUT_MS=15000")
	line("MT5_RETRY_ATTEMPTS=3")
	line("MT5_RETRY_DELAY_S=1.0")
	line("")
	line("# --- Reconnect otomatis ---------------------------------------------------")
	line("MT5_RECONNECT_PROBE_INTERVAL_S=5")
	line("")
	line("# --- Trailing stop --------------------------------------------------------")
	line("MT5_TRAILING_INTERVAL_MS=1000")
	line("")
	line("# --- Tick stream (WebSocket) ---------------------------------------------")
	line("MT5_STREAM_INTERVAL_MS=250")
	line("MT5_STREAM_MAX_SYMBOLS=40")
	line("MT5_STREAM_CLIENT_QUEUE_SIZE=200")
	line("")
	line("# --- Trading defaults -----------------------------------------------------")
	line("MT5_DEFAULT_MAGIC=20260101")
	line("MT5_DEFAULT_DEVIATION_POINTS=20")
	line("MT5_DEFAULT_COMMENT=mt5bridge")
	line("")
	line("# --- Notifikasi -----------------------------------------------------------")
	line("MT5_NOTIFY_ENABLED=true")
	line("MT5_NOTIFY_TELEGRAM_TOKEN=%s", stringValue(telegramToken))
	line("MT5_NOTIFY_TELEGRAM_CHAT_ID=%s", stringValue(bridge.NotifyTelegramChatID))
	line("MT5_NOTIFY_WEBHOOK_URL=%s", stringValue(bridge.NotifyWebhookURL))
	line("MT5_NOTIFY_WEBHOOK_SECRET=%s", stringValue(webhookSecret))
	line("MT5_NOTIFY_TIMEOUT_S=5.0")
	line("MT5_NOTIFY_QUEUE_SIZE=200")
	line("MT5_NOTIFY_EVENTS=position_opened,position_closed,order_cancelled,order_placed,order_modified,position_modified,trailing_started,trailing_sl_moved,trailing_stopped")
	line("")
	line("# --- Instance tunggal -----------------------------------------------------")
	line("MT5_INSTANCE_LOCK_FILE=run/%s.lock", shortID)
	line("MT5_STRICT_SINGLE_INSTANCE=false")
	line("")
	line("# --- Logging --------------------------------------------------------------")
	line("MT5_LOG_FILE=logs/%s.log", shortID)
	line("MT5_LOG_MAX_BYTES=5000000")
	line("MT5_LOG_BACKUP_COUNT=3")
	line("MT5_LOG_LEVEL=INFO")
	line("")
	line("# --- Security -------------------------------------------------------------")
	line("MT5_API_KEY=%s", apiKey)
	line("MT5_API_KEY_MIN_LENGTH=16")
	line("")
	line("# --- Mode aplikasi --------------------------------------------------------")
	line("# production -> /docs, /redoc, /openapi.json DIMATIKAN, API key wajib.")
	line("MT5_MODE=production")
	line("")
	line("MT5_CORS_ORIGINS=[\"*\"]")
	line("")
	line("# --- Batas data -----------------------------------------------------------")
	line("MT5_MAX_CANDLES=5000")
	line("MT5_MAX_TICKS=5000")
	line("MT5_MAX_BULK_ORDERS=20")

	return b.String(), nil
}

func (s *BridgeService) findAccount(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.Account, error) {
	account, err := s.accountRepository.FindByIDAnyOwner(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("find account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	return account, nil
}

func (s *BridgeService) ensureHostPortFree(
	ctx context.Context,
	host string,
	port int,
	excludeAccountID *uuid.UUID,
) error {
	existing, err := s.bridgeRepository.FindByHostPort(ctx, host, port, excludeAccountID)
	if err != nil {
		return fmt.Errorf("check host and port: %w", err)
	}

	if existing != nil {
		return ErrHostPortTaken
	}

	return nil
}

func (s *BridgeService) generateAPIKey() (string, string, error) {
	raw := make([]byte, bridgeAPIKeyBytes)

	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrSecretGeneration, err)
	}

	apiKey := hex.EncodeToString(raw)

	encrypted, err := s.cipher.Encrypt(apiKey)
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	return apiKey, encrypted, nil
}

func (s *BridgeService) decryptOptional(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}

	decrypted, err := s.cipher.Decrypt(*value)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	return &decrypted, nil
}

func normalizeBridgeConnection(
	host string,
	path *string,
	port int,
) (string, *string, int, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return "", nil, 0, ErrHostRequired
	}

	if utf8.RuneCountInString(host) > maxHostLength {
		return "", nil, 0, ErrHostTooLong
	}

	if strings.Contains(host, "://") || strings.ContainsAny(host, " \t") {
		return "", nil, 0, ErrHostInvalid
	}

	if port < 1 || port > 65535 {
		return "", nil, 0, ErrPortInvalid
	}

	if path != nil {
		trimmed := strings.TrimSpace(*path)
		if trimmed == "" {
			path = nil
		} else {
			if utf8.RuneCountInString(trimmed) > maxPathLength {
				return "", nil, 0, ErrPathTooLong
			}

			if !strings.HasPrefix(trimmed, "/") {
				trimmed = "/" + trimmed
			}

			path = &trimmed
		}
	}

	return host, path, port, nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// BridgeAddress returns host:port (with path when set) for calling the bridge.
func BridgeAddress(bridge *model.Bridge) string {
	address := bridge.Host + ":" + strconv.Itoa(bridge.Port)

	if bridge.Path != nil {
		address += *bridge.Path
	}

	return address
}
