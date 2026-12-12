package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func loadEnv() error {
	err := godotenv.Load()

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvBool(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	return strconv.ParseBool(value)
}

func getEnvInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("Unsuported integer: %s value key: %s", value, key)
	}

	return result, nil
}

func getEnvInt32(key string, fallback int32) (int32, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return int32(parsed), nil
}
