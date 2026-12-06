package match

import (
	"fmt"
	"log/slog"
	"time"
)

const (
	tickRate                   = 10 // 10 ticks per second (10Hz frequency). 100ms per between ticks.
	rows                       = 30
	cols                       = 40
	directionPlayer1 direction = Right
	directionPlayer2 direction = Left
	directionPlayer3 direction = Down
	initialXPlayer1            = 5
	initialXPlayer2            = 34
	initialXPlayer3            = 5
	initialYPlayer1            = 15
	initialYPlayer2            = 15
	initialYPlayer3            = 6
)

func mockCreateMatch(matchID int) *matchState {
	slog.Info(fmt.Sprintf("Match %d created", matchID))

	player1 := newPlayer(cellPlayer1, directionPlayer1, initialXPlayer1, initialYPlayer1)
	slog.Info(fmt.Sprintf(
		"Match %d/Player 1: (%d, %d), facing %s.",
		matchID,
		initialXPlayer1,
		initialYPlayer1,
		directionPlayer1,
	))

	player2 := newPlayer(cellPlayer2, directionPlayer2, initialXPlayer2, initialYPlayer2)
	slog.Info(fmt.Sprintf(
		"Match %d/Player 2: (%d, %d), facing %s.",
		matchID,
		initialXPlayer2,
		initialYPlayer2,
		directionPlayer2,
	))

	player3 := newPlayer(cellPlayer3, directionPlayer3, initialXPlayer3, initialYPlayer3)
	slog.Info(fmt.Sprintf(
		"Match %d/Player 3: (%d, %d), facing %s.",
		matchID,
		initialXPlayer3,
		initialYPlayer3,
		directionPlayer3,
	))

	gameArena := newArena(rows, cols, player1, player2, player3)
	s := newMatchState(gameArena, player1, player2, player3)

	return s
}

func mockClient(input *inputHandler) {
	time.Sleep(3 * (time.Second / tickRate)) // start sending commands in the third tick

	input.submit(command{
		playerID:  cellPlayer1,
		direction: Down,
	})

	input.submit(command{
		playerID:  cellPlayer2,
		direction: Up,
	})

	input.submit(command{
		playerID:  cellPlayer3,
		direction: Up,
	})
}

func startMatchLoop(matchID int) {
	ticker := time.NewTicker(time.Second / tickRate)
	defer ticker.Stop()

	tickCount := 0

	m := mockCreateMatch(matchID)
	input := newInputHandler()

	go mockClient(input)

	for range ticker.C {
		if m.isMatchFinished() {
			slog.Info(fmt.Sprintf("Match %d ended.", matchID))
			slog.Info(fmt.Sprintf("Match %d/%s", matchID, m.result.String()))
			return
		}
		simulateOneTick(m, input)
		tickCount++
		slog.Info(fmt.Sprintf("Match %d/Tick %d: %s", matchID, tickCount, m.getPlayerState(cellPlayer1)))
		slog.Info(fmt.Sprintf("Match %d/Tick %d: %s", matchID, tickCount, m.getPlayerState(cellPlayer2)))
		slog.Info(fmt.Sprintf("Match %d/Tick %d: %s", matchID, tickCount, m.getPlayerState(cellPlayer3)))
	}
}
