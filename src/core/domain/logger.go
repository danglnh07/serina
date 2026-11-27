package engine

import (
	"log/slog"
	"os"
)

// LOGGER is the global logger for the entire engine
var LOGGER = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelDebug,
}))
