
package main

import "testing"

// setupMatch creates an isolated match for each test.
func setupMatch(p1, p2 *player) *matchState {
	gameArena := newArena(rows, cols, p1, p2)
	commandCh := make(chan command)

	return newMathState(gameArena, commandCh, p1, p2)
}

func TestHandleCommand_ValidMove(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 34, 15)

	match := setupMatch(p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Right,
	})

	// Check player's new position.
	if p1.currX != 6 || p1.currY != 15 {
		t.Errorf("player position = (%d, %d), want (6, 15)", p1.currX, p1.currY)
	}

	// Check player's direction.
	if p1.currDirection != Right {
		t.Errorf("player direction = %v, want %v", p1.currDirection, Right)
	}

	// Check new cell contains player 1's trail.
	if got := match.gameArena.grid[15][6]; got != cellPlayer1 {
		t.Errorf("new cell = %d, want %d", got, cellPlayer1)
	}

	// Check previous trail remains.
	if got := match.gameArena.grid[15][5]; got != cellPlayer1 {
		t.Errorf("previous cell = %d, want %d", got, cellPlayer1)
	}

	if match.verdict != "" {
		t.Errorf("verdict = %q, want empty", match.verdict)
	}
}

func TestHandleCommand_WallCollision(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Left, 0, 15)
	p2 := newPlayer(cellPlayer2, Right, 34, 15)

	match := setupMatch(p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Left,
	})

	want := "player 1 eliminated"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}

func TestHandleCommand_TrailCollision(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 6, 15)

	match := setupMatch(p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Right,
	})

	want := "player 1 eliminated"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}

func TestHandleCommand_180DegreeTurn(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 34, 15)

	match := setupMatch(p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Left,
	})

	// The invalid turn should be ignored.
	if p1.currX != 5 || p1.currY != 15 {
		t.Errorf("player position = (%d, %d), want (5, 15)", p1.currX, p1.currY)
	}

	if p1.currDirection != Right {
		t.Errorf("player direction = %v, want %v", p1.currDirection, Right)
	}

	if match.verdict != "" {
		t.Errorf("verdict = %q, want empty", match.verdict)
	}

	// The cell to the left should remain empty.
	if got := match.gameArena.grid[15][4]; got != cellEmpty {
		t.Errorf("cell = %d, want %d", got, cellEmpty)
	}
}

func TestHandleCommand_Player2WallCollision(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 0, 15)

	match := setupMatch(p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer2,
		direction: Left,
	})

	want := "player 2 eliminated"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}

func TestHandleCommand_ChangeDirection(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 34, 15)

	match := setupMatch(p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Up,
	})

	if p1.currDirection != Up {
		t.Errorf("player direction = %v, want %v", p1.currDirection, Up)
	}

	if p1.currX != 5 || p1.currY != 14 {
		t.Errorf("player position = (%d, %d), want (5, 14)", p1.currX, p1.currY)
	}

	if got := match.gameArena.grid[14][5]; got != cellPlayer1 {
		t.Errorf("new cell = %d, want %d", got, cellPlayer1)
	}
}
