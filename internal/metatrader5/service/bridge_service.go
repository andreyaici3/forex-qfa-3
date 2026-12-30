package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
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

	ErrHostRequired     = errors.New("host is required")
	ErrHostTooLong      = errors.New("host must not exceed 255 characters")
	ErrHostInvalid      = errors.New("host must not contain a scheme (http://, https://) or spaces")
	ErrPortInvalid      = errors.New("port must be between 1 and 65535")
	ErrPathTooLong      = errors.New("path must not exceed 255 characters")
	ErrSchemeInvalid    = errors.New("scheme must be http or https")
	ErrMT5PortInvalid   = errors.New("mt5_port must be between 0 and 65535")
	ErrMagicInvalid     = errors.New("default_magic must be non-negative")
	ErrDeviationInvalid = errors.New("default_deviation_points must be non-negative")
	ErrCommentTooLong   = errors.New("default_comment must not exceed 255 characters")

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

	connMu     sync.RWMutex
	connCache  map[uuid.UUID]cachedBridgeConn
	pointMu    sync.RWMutex
	pointCache map[string]cachedSymbolPoint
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
		connCache:         make(map[uuid.UUID]cachedBridgeConn),
		pointCache:        make(map[string]cachedSymbolPoint),
	}
}

type BridgeInput struct {
	Scheme                 string
	Host                   string
	Path                   *string
	Port                   int
	TerminalPath           *string
	MT5Port                *int
	DefaultMagic           *int64
	DefaultDeviationPoints *int
	DefaultComment         *string
	NotifyEnabled          *bool
	NotifyTelegramToken    *string
	NotifyTelegramChatID   *string
	NotifyWebhookURL       *string
	NotifyWebhookSecret    *string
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

	settings, err := normalizeBridgeSettingsForCreate(input, port)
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
		AccountID:              accountID,
		Scheme:                 settings.scheme,
		Host:                   host,
		Path:                   path,
		Port:                   port,
		TerminalPath:           input.TerminalPath,
		MT5Port:                settings.mt5Port,
		DefaultMagic:           settings.defaultMagic,
		DefaultDeviationPoints: settings.defaultDeviation,
		DefaultComment:         settings.defaultComment,
		NotifyEnabled:          settings.notifyEnabled,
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

	enrichBridge(bridge)

	if err := s.bridgeRepository.Create(ctx, bridge); err != nil {
		if errors.Is(err, repository.ErrHostPortTaken) {
			return nil, nil, ErrHostPortTaken
		}

		return nil, nil, fmt.Errorf("create bridge: %w", err)
	}
	s.invalidateBridge(accountID)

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

	enrichBridge(bridge)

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

	if err := applyBridgeSettings(bridge, input, port); err != nil {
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
	s.invalidateBridge(accountID)

	enrichBridge(bridge)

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
	s.invalidateBridge(accountID)

	return nil
}

// NotifySecrets mengembalikan token Telegram dan secret webhook plaintext
// untuk diteruskan ke orchestrator saat install bridge.
func (s *BridgeService) NotifySecrets(
	ctx context.Context,
	accountID uuid.UUID,
) (string, string, error) {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return "", "", err
	}
	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return "", "", fmt.Errorf("find bridge: %w", err)
	}
	if bridge == nil {
		return "", "", ErrBridgeNotFound
	}
	telegramToken, err := s.decryptOptional(bridge.NotifyTelegramTokenEncrypted)
	if err != nil {
		return "", "", err
	}
	webhookSecret, err := s.decryptOptional(bridge.NotifyWebhookSecretEncrypted)
	if err != nil {
		return "", "", err
	}
	return stringValue(telegramToken), stringValue(webhookSecret), nil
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
	s.invalidateBridge(accountID)

	return &BridgeSecrets{APIKey: apiKey}, nil
}

func (s *BridgeService) ListAll(
	ctx context.Context,
) ([]*model.Bridge, error) {
	bridges, err := s.bridgeRepository.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list bridges: %w", err)
	}

	for _, bridge := range bridges {
		enrichBridge(bridge)
	}

	return bridges, nil
}

// EnsureDeploymentBridge makes sure an account has a bridge row pointing at
// the VPS host/port used by an orchestrator install, and returns the bridge
// together with its plaintext API key so the orchestrator can install it.
func (s *BridgeService) EnsureDeploymentBridge(
	ctx context.Context,
	accountID uuid.UUID,
	host string,
	port int,
	terminalPath ...string,
) (*model.Bridge, string, error) {
	if _, err := s.findAccount(ctx, accountID); err != nil {
		return nil, "", err
	}

	host, _, port, err := normalizeBridgeConnection(host, nil, port)
	if err != nil {
		return nil, "", err
	}

	terminal := ""
	if len(terminalPath) > 0 {
		terminal = strings.TrimSpace(terminalPath[0])
	}

	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, "", fmt.Errorf("find bridge: %w", err)
	}

	if bridge == nil {
		if err := s.ensureHostPortFree(ctx, host, port, &accountID); err != nil {
			return nil, "", err
		}

		apiKey, apiKeyEncrypted, err := s.generateAPIKey()
		if err != nil {
			return nil, "", err
		}

		bridge = &model.Bridge{
			AccountID:              accountID,
			Scheme:                 "http",
			Host:                   host,
			Port:                   port,
			APIKeyEncrypted:        apiKeyEncrypted,
			MT5Port:                port,
			DefaultMagic:           20260101,
			DefaultDeviationPoints: 20,
			DefaultComment:         "mt5bridge",
			NotifyEnabled:          true,
		}
		if terminal != "" {
			bridge.TerminalPath = &terminal
		}

		if err := s.bridgeRepository.Create(ctx, bridge); err != nil {
			if errors.Is(err, repository.ErrHostPortTaken) {
				return nil, "", ErrHostPortTaken
			}
			return nil, "", fmt.Errorf("create bridge: %w", err)
		}
		s.invalidateBridge(accountID)

		return bridge, apiKey, nil
	}

	apiKey, err := s.cipher.Decrypt(bridge.APIKeyEncrypted)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	changed := false
	if !strings.EqualFold(bridge.Host, host) || bridge.Port != port {
		if err := s.ensureHostPortFree(ctx, host, port, &accountID); err != nil {
			return nil, "", err
		}
		bridge.Host = host
		bridge.Port = port
		changed = true
	}
	// Deployment selalu memakai port bridge yang sama untuk listen MT5.
	if bridge.MT5Port != port {
		bridge.MT5Port = port
		changed = true
	}
	if strings.TrimSpace(bridge.Scheme) == "" {
		bridge.Scheme = "http"
		changed = true
	}
	if terminal != "" && (bridge.TerminalPath == nil || *bridge.TerminalPath != terminal) {
		bridge.TerminalPath = &terminal
		changed = true
	}
	if changed {
		if err := s.bridgeRepository.Update(ctx, bridge); err != nil {
			if errors.Is(err, repository.ErrHostPortTaken) {
				return nil, "", ErrHostPortTaken
			}
			return nil, "", fmt.Errorf("update bridge for deployment: %w", err)
		}
		s.invalidateBridge(accountID)
	}

	return bridge, apiKey, nil
}

// MemberBridge returns the bridge of an account only after verifying the
// account belongs to the requesting member.
func (s *BridgeService) MemberBridge(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) (*model.Bridge, error) {
	if _, err := s.findOwnedAccount(ctx, userID, accountID); err != nil {
		return nil, err
	}
	bridge, err := s.bridgeRepository.FindByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("find bridge: %w", err)
	}
	if bridge == nil {
		return nil, ErrBridgeNotFound
	}
	enrichBridge(bridge)
	return bridge, nil
}

func (s *BridgeService) MemberCheckHealth(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) (*model.Bridge, *model.BridgeHealth, error) {
	bridge, err := s.MemberBridge(ctx, userID, accountID)
	if err != nil {
		return nil, nil, err
	}
	apiKey, err := s.cipher.Decrypt(bridge.APIKeyEncrypted)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrEncryption, err)
	}
	var health model.BridgeHealth
	if err := s.callBridge(ctx, bridge, apiKey, "/health", &health); err != nil {
		return bridge, nil, err
	}
	return bridge, &health, nil
}

func (s *BridgeService) MemberCheckAccount(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) (*model.Bridge, *model.BridgeAccountInfo, error) {
	bridge, err := s.MemberBridge(ctx, userID, accountID)
	if err != nil {
		return nil, nil, err
	}
	apiKey, err := s.cipher.Decrypt(bridge.APIKeyEncrypted)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrEncryption, err)
	}
	var info model.BridgeAccountInfo
	if err := s.callBridge(ctx, bridge, apiKey, "/account/info", &info); err != nil {
		return bridge, nil, err
	}
	return bridge, &info, nil
}

func (s *BridgeService) findOwnedAccount(
	ctx context.Context,
	userID uuid.UUID,
	accountID uuid.UUID,
) (*model.Account, error) {
	account, err := s.accountRepository.FindByID(ctx, userID, accountID)
	if err != nil {
		return nil, fmt.Errorf("find account: %w", err)
	}
	if account == nil {
		return nil, ErrAccountNotFound
	}
	return account, nil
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
	mt5Port := bridge.MT5Port
	if mt5Port <= 0 {
		mt5Port = bridge.Port
	}
	line("MT5_PORT=%d", mt5Port)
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
	magic := bridge.DefaultMagic
	if magic == 0 {
		magic = 20260101
	}
	deviation := bridge.DefaultDeviationPoints
	if deviation == 0 {
		deviation = 20
	}
	comment := bridge.DefaultComment
	if comment == "" {
		comment = "mt5bridge"
	}
	line("MT5_DEFAULT_MAGIC=%d", magic)
	line("MT5_DEFAULT_DEVIATION_POINTS=%d", deviation)
	line("MT5_DEFAULT_COMMENT=%s", comment)
	line("")
	line("# --- Notifikasi -----------------------------------------------------------")
	line("MT5_NOTIFY_ENABLED=%t", bridge.NotifyEnabled)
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

type bridgeSettings struct {
	scheme           string
	mt5Port          int
	defaultMagic     int64
	defaultDeviation int
	defaultComment   string
	notifyEnabled    bool
}

func normalizeBridgeSettingsForCreate(input BridgeInput, restPort int) (bridgeSettings, error) {
	settings := bridgeSettings{
		scheme:           "http",
		mt5Port:          restPort,
		defaultMagic:     20260101,
		defaultDeviation: 20,
		defaultComment:   "mt5bridge",
		notifyEnabled:    true,
	}
	if v := strings.ToLower(strings.TrimSpace(input.Scheme)); v != "" {
		if v != "http" && v != "https" {
			return settings, ErrSchemeInvalid
		}
		settings.scheme = v
	}
	if input.MT5Port != nil {
		if *input.MT5Port < 0 || *input.MT5Port > 65535 {
			return settings, ErrMT5PortInvalid
		}
		settings.mt5Port = *input.MT5Port
	}
	if input.DefaultMagic != nil {
		if *input.DefaultMagic < 0 {
			return settings, ErrMagicInvalid
		}
		settings.defaultMagic = *input.DefaultMagic
	}
	if input.DefaultDeviationPoints != nil {
		if *input.DefaultDeviationPoints < 0 {
			return settings, ErrDeviationInvalid
		}
		settings.defaultDeviation = *input.DefaultDeviationPoints
	}
	if input.DefaultComment != nil {
		trimmed := strings.TrimSpace(*input.DefaultComment)
		if utf8.RuneCountInString(trimmed) > maxPathLength {
			return settings, ErrCommentTooLong
		}
		if trimmed != "" {
			settings.defaultComment = trimmed
		}
	}
	if input.NotifyEnabled != nil {
		settings.notifyEnabled = *input.NotifyEnabled
	}
	return settings, nil
}

func applyBridgeSettings(bridge *model.Bridge, input BridgeInput, restPort int) error {
	if v := strings.ToLower(strings.TrimSpace(input.Scheme)); v != "" {
		if v != "http" && v != "https" {
			return ErrSchemeInvalid
		}
		bridge.Scheme = v
	}
	if bridge.Scheme == "" {
		bridge.Scheme = "http"
	}
	if input.MT5Port != nil {
		if *input.MT5Port < 0 || *input.MT5Port > 65535 {
			return ErrMT5PortInvalid
		}
		bridge.MT5Port = *input.MT5Port
	} else if bridge.MT5Port <= 0 {
		bridge.MT5Port = restPort
	}
	if input.DefaultMagic != nil {
		if *input.DefaultMagic < 0 {
			return ErrMagicInvalid
		}
		bridge.DefaultMagic = *input.DefaultMagic
	}
	if input.DefaultDeviationPoints != nil {
		if *input.DefaultDeviationPoints < 0 {
			return ErrDeviationInvalid
		}
		bridge.DefaultDeviationPoints = *input.DefaultDeviationPoints
	}
	if input.DefaultComment != nil {
		trimmed := strings.TrimSpace(*input.DefaultComment)
		if utf8.RuneCountInString(trimmed) > maxPathLength {
			return ErrCommentTooLong
		}
		bridge.DefaultComment = trimmed
	}
	if input.NotifyEnabled != nil {
		bridge.NotifyEnabled = *input.NotifyEnabled
	}
	return nil
}

func enrichBridge(bridge *model.Bridge) {
	if bridge == nil {
		return
	}
	bridge.HasAPIKey = bridge.APIKeyEncrypted != ""
	bridge.HasNotifyTelegramToken = bridge.NotifyTelegramTokenEncrypted != nil && *bridge.NotifyTelegramTokenEncrypted != ""
	bridge.HasNotifyWebhookSecret = bridge.NotifyWebhookSecretEncrypted != nil && *bridge.NotifyWebhookSecretEncrypted != ""
	if bridge.Scheme == "" {
		bridge.Scheme = "http"
	}
	if bridge.DefaultMagic == 0 {
		bridge.DefaultMagic = 20260101
	}
	if bridge.DefaultDeviationPoints == 0 {
		bridge.DefaultDeviationPoints = 20
	}
	if bridge.DefaultComment == "" {
		bridge.DefaultComment = "mt5bridge"
	}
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
