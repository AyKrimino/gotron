package match

import "time"

const (
	tickRate                   = 10 // 10 ticks per second (10Hz frequency). 100ms per between ticks.
	rows                       = 30
	cols                       = 40
	directionPlayer1 direction = Right
	directionPlayer2 direction = Left
	initialXPlayer1            = 5
	initialXPlayer2            = 34
	initialYPlayer1            = 15
	initialYPlayer2            = 15
)

func createMatch() *matchState {
	player1 := newPlayer(cellPlayer1, directionPlayer1, initialXPlayer1, initialYPlayer1)
	player2 := newPlayer(cellPlayer2, directionPlayer2, initialXPlayer2, initialYPlayer2)
	gameArena := newArena(rows, cols, player1, player2)
	s := newMathState(gameArena, player1, player2)

	return s
}

func StartMatchLoop() {
	ticker := time.NewTicker(time.Second / tickRate)
	defer ticker.Stop()

	m := createMatch()
	input := newInputHandler()

	for range ticker.C {
		if m.isMatchFinished() {
			// match ended
			return
		}
		simulateOneTick(m, input)
	}
}
