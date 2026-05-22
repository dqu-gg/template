package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/example/webservice/internal/api"
	"github.com/example/webservice/internal/config"
	"github.com/example/webservice/internal/db"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect db", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	router := api.NewRouter(pool)

	slog.Info("starting server", "addr", ":"+cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
