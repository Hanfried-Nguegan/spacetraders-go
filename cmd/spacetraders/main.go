package main

import (
	"io"
	"log/slog"
	"os"

	"github.com/Hanfried-Nguegan/spacetraders-go/internal/config"
	"github.com/Hanfried-Nguegan/spacetraders-go/internal/logging"
)

func main() {
	os.Exit(run(os.Stderr))
}

func run(output io.Writer) int {
	var logLevel slog.LevelVar
	logLevel.Set(slog.LevelInfo)

	logger := logging.New(output, &logLevel)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Configuration loading failed", "error", err)
		return 1
	}

	logLevel.Set(cfg.LogLevel)

	logger.Debug("Logging configured", "log_level", cfg.LogLevel.String())

	logger.Info("Galactic Mission Control")
	logger.Info("SpaceTraders Fleet Management Platform")
	logger.Info("Configuration loaded successfully")
	logger.Info("Initializing mission control...")

	return 0
}
