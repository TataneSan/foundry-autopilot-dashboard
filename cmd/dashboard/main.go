package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/application"
	"github.com/TataneSan/foundry-autopilot-dashboard/internal/infrastructure/filesystem"
	ghclient "github.com/TataneSan/foundry-autopilot-dashboard/internal/infrastructure/github"
	systemreader "github.com/TataneSan/foundry-autopilot-dashboard/internal/infrastructure/system"
	"github.com/TataneSan/foundry-autopilot-dashboard/internal/interfaces/httpapi"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	root := env("AUTOPILOT_ROOT", "/srv/foundry-autopilot")
	unit := env("AUTOPILOT_UNIT", "foundry-droid-autopilot.service")
	repository := env("GITHUB_REPOSITORY", "TataneSan/foundry")
	address := env("LISTEN_ADDRESS", "127.0.0.1:8787")

	dashboard := application.NewDashboard(filesystem.New(root), systemreader.New(unit), ghclient.New(repository))
	server := &http.Server{Addr: address, Handler: httpapi.New(dashboard, logger).Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 75 * time.Second}

	go func() {
		logger.Info("dashboard listening", "address", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server stopped", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("shutdown failed", "error", err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
