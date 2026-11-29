package logging

import (
	"io"
	"log/slog"
)

// New creates a structured JSON logger with the supplied output and log level.
func New(output io.Writer, level slog.Leveler) *slog.Logger {
	options := &slog.HandlerOptions{
		Level: level,
	}

	handler := slog.NewJSONHandler(output, options)

	return slog.New(handler).With(
		"service", "galactic-mission-control",
	)
}
