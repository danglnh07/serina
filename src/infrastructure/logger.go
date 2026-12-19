package infrastructure

import (
	"io"
	"log/slog"
)

// GetLogger return a logger with writer and minimum log level configured
func GetLogger(writer io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: level,
	}))
}
