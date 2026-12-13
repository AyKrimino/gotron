package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/AyKrimino/gotron/cmd/client"
	"github.com/AyKrimino/gotron/internal/api"
	"github.com/AyKrimino/gotron/internal/config"
	"github.com/AyKrimino/gotron/internal/logger"
	"github.com/AyKrimino/gotron/internal/match"
)

func main() {
	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, syscall.SIGINT, syscall.SIGTERM)

	logger.Setup()

	serverCfg, err := config.LoadServerConfig("server.yaml")
	if err != nil {
		slog.Warn("Error loading server config, using defaults", "config_err", err)
	}

	gameCfg, err := config.LoadGameConfig("game.yaml")
	if err != nil {
		slog.Warn("Error loading game config, using defaults", "config_err", err)
	}

	slog.Info("GoTron server started.")

	m := match.NewManager(serverCfg, gameCfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})

	httpServer := api.NewServer(serverCfg, m)

	go func() {
		if err := httpServer.Start(ctx); err != nil {
			slog.Error("Server failed", "error", err)
		}
	}()

	go func() {
		defer close(done)
		m.Run(ctx)
	}()

	for range 2 {
		matchID, _ := m.CreateMatch(2)
		_ = m.JoinMatch(matchID) // let player 2 join here

		go func(id int) {
			client.Run(id, m)
		}(matchID)

	}

	<-stopCh

	slog.Info("Received shutdown signal, stopping match manager")

	cancel()

	<-done
	slog.Info("Server shutdown complete")
}
