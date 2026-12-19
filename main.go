package main

import (
	"log/slog"
	"os"

	serina "serina/src/core/application"
	"serina/src/infrastructure"
	"serina/src/presentation/web"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "web", "serve", "server":
			logger := infrastructure.GetLogger(os.Stdout, slog.LevelInfo)
			if err := web.NewServer(logger).Start(); err != nil {
				logger.Error("web server stopped", "error", err)
				os.Exit(1)
			}
			return
		}
	}

	serina.RunUCI(os.Stdin, os.Stdout)
}
