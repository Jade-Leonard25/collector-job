package main

import (
	"log/slog"
	"os"

	"collector-job/internal/backend"
)

func main() {
	cfg, err := backend.LoadConfig(".env")
	if err == nil {
		err = backend.Run(cfg, []string{"workable"})
	}
	if err != nil {
		slog.Error("Workable service stopped", "error", err)
		os.Exit(1)
	}
}
