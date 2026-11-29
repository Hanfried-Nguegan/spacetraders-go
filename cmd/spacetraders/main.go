package main

import (
	"log/slog"
	"os"

	"github.com/Hanfried-Nguegan/spacetraders-go/internal/config"
	"github.com/Hanfried-Nguegan/spacetraders-go/internal/logging"
)

func main() {
	var logLevel slog.LevelVar
	logLevel.Set(slog.LevelInfo)

	logger := logging.New(os.Stderr, &logLevel)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Configuration loading failed", "error", err)
		os.Exit(1)
	}

	logLevel.Set(cfg.LogLevel)

	logger.Debug("Logging configured", "log_level", cfg.LogLevel.String())

	logger.Info("Galactic Mission Control")
	logger.Info("SpaceTraders Fleet Management Platform")
	logger.Info("Configuration loaded successfully")
	logger.Info("Initializing mission control...")
}
