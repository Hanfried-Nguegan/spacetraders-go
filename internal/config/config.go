package config

import (
	"errors"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Token    string
	LogLevel slog.Level
}

func parseLogLevel() (slog.Level, error) {
	level := strings.ToUpper(strings.TrimSpace(os.Getenv("LOG_LEVEL")))

	switch level {
	case "", "INFO":
		return slog.LevelInfo, nil
	case "DEBUG":
		return slog.LevelDebug, nil
	case "WARN":
		return slog.LevelWarn, nil
	case "ERROR":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, errors.New("LOG_LEVEL must be DEBUG, INFO, WARN or ERROR")
	}
}

func Load() (Config, error) {
	token, exists := os.LookupEnv("SPACETRADERS_TOKEN")

	if !exists {
		return Config{}, errors.New("SPACETRADERS_TOKEN is not set")
	}

	if strings.TrimSpace(token) == "" {
		return Config{}, errors.New("SPACETRADERS_TOKEN must not be empty")
	}

	logLevel, err := parseLogLevel()
	if err != nil {
		return Config{}, err
	}

	return Config{
		Token:    token,
		LogLevel: logLevel,
	}, nil
}
