package client

import (
	"log/slog"
	"time"

	"github.com/AyKrimino/gotron/internal/match"
)

func Run(matchID int, m match.Manager) {
	time.Sleep(time.Second / time.Duration(5))

	if err := m.SubmitCommand(matchID, 1, match.Down); err != nil {
		slog.Error("Error submitting command", "command_err", err)
	}

	if err := m.SubmitCommand(matchID, 2, match.Up); err != nil {
		slog.Error("Error submitting command", "command_err", err)
	}
}
