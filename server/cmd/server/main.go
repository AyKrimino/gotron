package main

import (
	"log/slog"

	"github.com/AyKrimino/gotron/cmd/client"
	"github.com/AyKrimino/gotron/internal/config"
	"github.com/AyKrimino/gotron/internal/logger"
	"github.com/AyKrimino/gotron/internal/match"
)

func main() {
	logger.Setup()

	serverCfg, err := config.LoadServerConfig("config/server.yaml")
	if err != nil {
		slog.Warn("Error loading server config, using defaults", "config_err", err)
	}

	gameCfg, err := config.LoadGameConfig("config/game.yaml")
	if err != nil {
		slog.Warn("Error loading game config, using defaults", "config_err", err)
	}

	slog.Info("GoTron server started.")

	m := match.NewManager(serverCfg, gameCfg)

	for range 5 {
		matchID := m.CreateMatch(2)

		go func(id int) {
			client.Run(matchID, m)
		}(matchID)
	}

	m.Run()
}
