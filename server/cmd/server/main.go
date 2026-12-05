package main

import (
	"fmt"
	"log/slog"
)

type Direction uint8

const (
	Up Direction = iota
	Right
	Down
	Left
)

func (d Direction) isOpposite(d2 Direction) bool {
	switch d2 {
	case Up:
		return d == Down
	case Right:
		return d == Left
	case Down:
		return d == Up
	case Left:
		return d == Right
	default:
		return false
	}
}

const (
	rows = 30
	cols = 40

	cellEmpty        int8      = 0
	cellPlayer1      int8      = 1
	cellPlayer2      int8      = 2
	directionPlayer1 Direction = Right
	directionPlayer2 Direction = Left
	initialXPlayer1  int8      = 5
	initialXPlayer2  int8      = 34
	initialYPlayer1  int8      = 15
	initialYPlayer2  int8      = 15
)

type player struct {
	trailID       int8
	currDirection Direction
	currX         int8
	currY         int8
}

func (p *player) getNextPosition(dir Direction) (int8, int8) {
	x, y := p.currX, p.currY
	switch dir {
	case Up:
		y -= 1
	case Right:
		x += 1
	case Down:
		y += 1
	case Left:
		x -= 1
	}
	return x, y
}

func newPlayer(
	trailID int8,
	initialDirection Direction,
	initialX, initialY int8,
) *player {
	return &player{
		trailID:       trailID,
		currDirection: initialDirection,
		currX:         initialX,
		currY:         initialY,
	}
}

// TODO: move this to where it belongs
var (
	player1 = newPlayer(cellPlayer1, directionPlayer1, initialXPlayer1, initialYPlayer1)
	player2 = newPlayer(cellPlayer2, directionPlayer2, initialXPlayer2, initialYPlayer2)
)

// TODO: make this inside a dedicated interface
func getPlayerByID(playerID int8) *player {
	if playerID == cellPlayer1 {
		return player1
	}
	return player2
}

func getOpponentByPlayerID(playerID int8) *player {
	if playerID == cellPlayer1 {
		return player2
	}
	return player1
}

type arena struct {
	height int
	width  int
	grid   [][]int8
}

func newArena(rows, cols int, players ...*player) *arena {
	grid := make([][]int8, rows)
	for i := range grid {
		grid[i] = make([]int8, cols)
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

type command struct {
	playerID  int8
	direction Direction
}

type matchState struct {
	gameArena *arena
	players   []*player
	commandCh <-chan command

	// verdict value will be set at the end of match, initially empty, it could be "player X winner" or "draw"
	verdict string // TODO: choose a better type
}

func newMathState(gameArena *arena, commandCh <-chan command, players ...*player) *matchState {
	return &matchState{
		gameArena: gameArena,
		commandCh: commandCh,
		players:   players,
	}
}

// TODO: make it handle more than one 2 players.
func (s *matchState) handleCommand(cmd command) {
	p := getPlayerByID(cmd.playerID)
	o := getOpponentByPlayerID(cmd.playerID)
	nextX, nextY := p.getNextPosition(cmd.direction)

	// case1: Hit a wall.
	if nextX >= cols || nextX < 0 || nextY >= rows || nextY < 0 {
		s.verdict = fmt.Sprintf("%d won", o.trailID)
		return
	}

	// case2: player cannot make a 180-degree turn.
	if p.currDirection.isOpposite(cmd.direction) {
		s.verdict = fmt.Sprintf("%d won", o.trailID)
		return
	}

	// case3: Enter a cell that already contains a trail.
	// case4: Enter the same cell as another player.
	if s.gameArena.grid[nextY][nextX] != cellEmpty {
		s.verdict = fmt.Sprintf("%d won", o.trailID)
		return
	}

	s.gameArena.grid[nextY][nextX] = cmd.playerID
}

func gameLoop(match *matchState) {
	for {
		if match.verdict != "" {
			slog.Info("The match has ended", "match_verdict", match.verdict)
		}

		cmd := <-match.commandCh
		match.handleCommand(cmd)
	}
}

func main() {
	gameArena := newArena(rows, cols, player1, player2)

	slog.Info("Initialized player", "player1", player1)
	slog.Info("Initialized player", "player2", player2)
	slog.Info("Initialized game arena", "game_arena", gameArena)

	commandCh := make(chan command)

	matchState := newMathState(gameArena, commandCh, player1, player2)

	slog.Info("Game Server running...")

	go gameLoop(matchState)

	for {
	}
}
