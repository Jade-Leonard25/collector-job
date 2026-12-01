package main

import (
	"log/slog"
	"os"

	"collector-job/internal/backend"
)

func main() {
	cfg, err := backend.LoadConfig(".env")
	if err == nil {
		err = backend.Run(cfg, []string{"ashby"})
	}
	if err != nil {
		slog.Error("Ashby service stopped", "error", err)
		os.Exit(1)
	}
}
