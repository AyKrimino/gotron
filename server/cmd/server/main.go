package main

import (
	"log/slog"

	"github.com/AyKrimino/gotron/internal/logger"
	"github.com/AyKrimino/gotron/internal/match"
)

func main() {
    logger.Setup()

	slog.Info("GoTron server started.")
	match.StartMatchLoop()
}
