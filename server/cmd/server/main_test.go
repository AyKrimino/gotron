package main

import "testing"

// setupMatch creates an isolated match for each test.
func setupMatch(t *testing.T, p1, p2 *player) *matchState {
	t.Helper()

	// Save and restore global players.
	oldPlayer1, oldPlayer2 := player1, player2

	player1, player2 = p1, p2

	t.Cleanup(func() {
		player1, player2 = oldPlayer1, oldPlayer2
	})

	gameArena := newArena(rows, cols, p1, p2)
	commandCh := make(chan command)

	return newMathState(gameArena, commandCh, p1, p2)
}

func TestHandleCommand_ValidMove(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 34, 15)

	match := setupMatch(t, p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Right,
	})

	// Check that the new cell contains player 1's trail.
	if got := match.gameArena.grid[15][6]; got != cellPlayer1 {
		t.Errorf("new cell = %d, want %d", got, cellPlayer1)
	}

	// Check that the previous trail remains.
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

	match := setupMatch(t, p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Left,
	})

	want := "2 won"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}

func TestHandleCommand_TrailCollision(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 6, 15)

	match := setupMatch(t, p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Right,
	})

	want := "2 won"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}

func TestHandleCommand_180DegreeTurn(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 6, 15)

	match := setupMatch(t, p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer1,
		direction: Left,
	})

	want := "2 won"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}

func TestHandleCommand_Player2WallCollision(t *testing.T) {
	p1 := newPlayer(cellPlayer1, Right, 5, 15)
	p2 := newPlayer(cellPlayer2, Left, 0, 15)

	match := setupMatch(t, p1, p2)

	match.handleCommand(command{
		playerID:  cellPlayer2,
		direction: Left,
	})

	want := "1 won"

	if match.verdict != want {
		t.Errorf("verdict = %q, want %q", match.verdict, want)
	}
}
