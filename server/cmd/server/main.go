package main

import (
	"log/slog"

	"github.com/AyKrimino/gotron/internal/match"
)

func main() {
	slog.Info("GoTron server started.")
	match.StartMatchLoop()
}
