package main

import "log/slog"

type Direction uint8

const (
	Top Direction = iota
	Right
	Left
	Down
)

const (
	rows = 30
	cols = 40

	cellEmpty        uint8     = 0
	cellPlayer1      uint8     = 1
	cellPlayer2      uint8     = 2
	directionPlayer1 Direction = Right
	directionPlayer2 Direction = Left
	initialXPlayer1  uint8     = 5
	initialXPlayer2  uint8     = 34
	initialYPlayer1  uint8     = 15
	initialYPlayer2  uint8     = 15
)

type player struct {
	trailID       uint8
	currDirection Direction
	currX         uint8
	currY         uint8
}

func newPlayer(
	trailID uint8,
	initialDirection Direction,
	initialX, initialY uint8,
) *player {
	return &player{
		trailID:       trailID,
		currDirection: initialDirection,
		currX:         initialX,
		currY:         initialY,
	}
}

type arena struct {
	height int
	width  int
	grid   [][]uint8
}

func newArena(rows, cols int, players ...player) *arena {
	grid := make([][]uint8, rows)
	for i := range grid {
		grid[i] = make([]uint8, cols)
	}

	for _, player := range players {
		grid[player.currY][player.currX] = player.trailID
	}

	return &arena{
		grid:   grid,
		height: rows,
		width:  cols,
	}
}

func main() {
	player1 := newPlayer(cellPlayer1, directionPlayer1, initialXPlayer1, initialYPlayer1)
	player2 := newPlayer(cellPlayer2, directionPlayer2, initialXPlayer2, initialYPlayer2)
	gameArena := newArena(rows, cols, *player1, *player2)

	slog.Info("Initialized player", "player1", player1)
	slog.Info("Initialized player", "player2", player2)
	slog.Info("Initialized game arena", "game_arena", gameArena)

	slog.Info("Game Server running...")
	for {
	}
}
