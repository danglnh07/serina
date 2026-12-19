package serina

import (
	"log/slog"
	"os"

	"serina/src/infrastructure"
)

// LOGGER is the global logger for the entire engine
var logger = infrastructure.GetLogger(os.Stderr, slog.LevelDebug)
