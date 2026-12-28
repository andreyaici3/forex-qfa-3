package config

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	AppName                string
	AppEnv                 string
	LogLevel               string
	TradingMode            string
	AllowLiveTrading       bool
	CORS                   CORSConfig
	Database               Database
	JWT                    JWTConfig
	MetaTrader5            MetaTrader5Config
	SignalAPIKey           string
	SignalAllowedChatID    string
	MT5OrchestratorURL     string
	MT5OrchestratorAPIKey  string
	MT5OrchestratorTimeout time.Duration
}

// CORSConfig controls browser cross-origin access. Origins are parsed from a
// comma-separated list; an empty list disables CORS entirely.
type CORSConfig struct {
	AllowedOrigins []string
}

type MetaTrader5Config struct {
	CredentialsKey string
}

type Database struct {
	Host        string
	Port        int
	User        string
	Pass        string
	SSLMode     string
	Name        string
	MaxConns    int32
	MinConns    int32
	AutoMigrate bool
}

type JWTConfig struct {
	Secret         string
	AccessTokenTTL time.Duration
}

func Load() (*Config, error) {
	if err := loadEnv(); err != nil {
		return nil, fmt.Errorf("failed to load environment: %w", err)
	}

	allowLiveTrading, err := getEnvBool(
		"ALLOW_LIVE_TRADING",
		false,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid ALLOW_LIVE_TRADING: %w", err)
	}

	portDb, err := getEnvInt("DB_PORT", 0)
	if err != nil {
		return nil, err
	}

	maxConns, err := getEnvInt32("DB_MAX_CONNS", 10)
	if err != nil {
		return nil, err
	}

	minConns, err := getEnvInt32("DB_MIN_CONNS", 2)
	if err != nil {
		return nil, err
	}

	autoMigrate, err := getEnvBool("DB_AUTO_MIGRATE", true)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_AUTO_MIGRATE: %w", err)
	}

	jwtTtl, err := time.ParseDuration(
		getEnv("JWT_ACCESS_TOKEN_TTL", "15m"),
	)

	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TOKEN_TTL: %w", err)
	}

	orchTimeoutSec, err := getEnvInt("MT5_ORCHESTRATOR_TIMEOUT_SEC", 15)
	if err != nil {
		return nil, fmt.Errorf("invalid MT5_ORCHESTRATOR_TIMEOUT_SEC: %w", err)
	}
	if orchTimeoutSec <= 0 {
		orchTimeoutSec = 15
	}

	cfg := &Config{
		AppName: getEnv("APP_NAME", "forex-executor"),
		AppEnv: strings.ToLower(
			getEnv("APP_ENV", "development"),
		),
		LogLevel: strings.ToLower(
			getEnv("LOG_LEVEL", "debug"),
		),
		TradingMode: strings.ToLower(
			getEnv("TRADING_MODE", "paper"),
		),
		AllowLiveTrading: allowLiveTrading,
		CORS: CORSConfig{
			AllowedOrigins: splitCommaList(
				getEnv("ALLOWED_ORIGINS", ""),
			),
		},
		Database: Database{
			Host:        getEnv("DB_HOST", ""),
			Port:        portDb,
			Pass:        getEnv("DB_PASS", ""),
			User:        getEnv("DB_USER", ""),
			Name:        getEnv("DB_NAME", ""),
			SSLMode:     getEnv("DB_SSLMODE", "disable"),
			MaxConns:    maxConns,
			MinConns:    minConns,
			AutoMigrate: autoMigrate,
		},
		JWT: JWTConfig{
			Secret:         getEnv("JWT_SECRET", ""),
			AccessTokenTTL: jwtTtl,
		},
		MetaTrader5: MetaTrader5Config{
			CredentialsKey: getEnv("MT5_CREDENTIALS_KEY", ""),
		},
		SignalAPIKey:           getEnv("SIGNAL_API_KEY", ""),
		SignalAllowedChatID:    strings.TrimSpace(getEnv("SIGNAL_ALLOWED_CHAT_ID", "")),
		MT5OrchestratorURL:     strings.TrimSpace(getEnv("MT5_ORCHESTRATOR_URL", "http://192.168.0.105:8090")),
		MT5OrchestratorAPIKey:  strings.TrimSpace(getEnv("MT5_ORCHESTRATOR_API_KEY", "")),
		MT5OrchestratorTimeout: time.Duration(orchTimeoutSec) * time.Second,
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	switch c.AppEnv {
	case "development", "staging", "production":
	default:
		return fmt.Errorf("invalid APP_ENV: %s", c.AppEnv)
	}

	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid LOG_LEVEL: %s", c.LogLevel)
	}

	switch c.TradingMode {
	case "paper":
	case "live":
		if !c.AllowLiveTrading {
			return fmt.Errorf(
				"live trading is disabled: ALLOW_LIVE_TRADING must be true",
			)
		}
	default:
		return fmt.Errorf(
			"invalid TRADING_MODE: %s",
			c.TradingMode,
		)
	}

	errDb := c.validateDbEnv()
	if errDb != nil {
		return errDb
	}

	if len(c.JWT.Secret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}

	if c.JWT.AccessTokenTTL <= 0 {
		return fmt.Errorf("JWT_ACCESS_TOKEN_TTL must be greater than 0")
	}

	if err := c.validateMetaTrader5(); err != nil {
		return err
	}

	return nil
}

func splitCommaList(value string) []string {
	parts := strings.Split(value, ",")

	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, strings.TrimRight(trimmed, "/"))
		}
	}

	return origins
}

func (c *Config) validateMetaTrader5() error {
	if strings.TrimSpace(c.MetaTrader5.CredentialsKey) == "" {
		return fmt.Errorf("MT5_CREDENTIALS_KEY is required")
	}

	key, err := base64.StdEncoding.DecodeString(
		strings.TrimSpace(c.MetaTrader5.CredentialsKey),
	)
	if err != nil {
		return fmt.Errorf("MT5_CREDENTIALS_KEY must be base64 encoded: %w", err)
	}

	if len(key) != 32 {
		return fmt.Errorf("MT5_CREDENTIALS_KEY must decode to 32 bytes")
	}

	return nil
}

func (c *Config) validateDbEnv() error {
	if c.Database.Host == "" {
		return fmt.Errorf("DB_HOST is required")
	}

	if c.Database.Port == 0 {
		return fmt.Errorf("DB_PORT is required")
	}

	if c.Database.User == "" {
		return fmt.Errorf("DB_USER is required")
	}

	if c.Database.Name == "" {
		return fmt.Errorf("DB_NAME is required")
	}

	if c.Database.MaxConns < 1 {
		return fmt.Errorf("DB_MAX_CONNS must be greater than 0")
	}

	if c.Database.MinConns < 0 {
		return fmt.Errorf("DB_MIN_CONNS cannot be negative")
	}

	if c.Database.MinConns > c.Database.MaxConns {
		return fmt.Errorf("DB_MIN_CONNS cannot exceed DB_MAX_CONNS")
	}

	return nil
}
