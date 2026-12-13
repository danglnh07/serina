package serina

import (
	"log/slog"
	"os"
)

// LOGGER is the global logger for the entire engine
var LOGGER = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
	Level: slog.LevelDebug,
}))
