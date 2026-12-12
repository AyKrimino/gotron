package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AyKrimino/gotron/cmd/client"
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

	go m.Run()

	for range 100 {
		matchID, _ := m.CreateMatch(2)

		go func(id int) {
			client.Run(id, m)
		}(matchID)

		time.Sleep(1 * time.Millisecond)
	}

	<-stopCh

	slog.Info("Received shutdown signal, stopping match manager")
}
