package match

// TODO: handle more than 2 players
func simulateOneTick(s *matchState, input *inputHandler) {
	var (
		player1        = s.getPlayerByID(cellPlayer1)
		player2        = s.getPlayerByID(cellPlayer2)
		player1NextX   *int
		player1NextY   *int
		player1NextDir direction
		player2NextX   *int
		player2NextY   *int
		player2NextDir direction
		player1Failed  = false
		player2Failed  = false
	)

	select {
	case cmd := <-input.commandCh:
		if !cmd.isValid() {
			break // TODO: handle errors, ignore for now
		}

		switch cmd.playerID {
		case player1.trailID:
			x, y := player1.getNextPosition(cmd.direction)
			player1NextX = &x
			player1NextY = &y
			player1NextDir = cmd.direction
		case player2.trailID:
			x, y := player2.getNextPosition(cmd.direction)
			player2NextX = &x
			player2NextY = &y
			player2NextDir = cmd.direction
		}
	default:
	}

	if player1NextX == nil || player1NextY == nil {
		x, y := player1.getNextPosition(player1.currDirection)
		player1NextX = &x
		player1NextY = &y
		player1NextDir = player1.currDirection
	}

	if player2NextX == nil || player2NextY == nil {
		x, y := player2.getNextPosition(player2.currDirection)
		player2NextX = &x
		player2NextY = &y
		player2NextDir = player2.currDirection
	}

	if !s.gameArena.isInBoundries(*player1NextX, *player1NextY) {
		player1Failed = true
	}
	if !s.gameArena.isInBoundries(*player2NextX, *player2NextY) {
		player2Failed = true
	}
	if s.gameArena.isCellOccupied(*player1NextX, *player1NextY) {
		player1Failed = true
	}
	if s.gameArena.isCellOccupied(*player2NextX, *player2NextY) {
		player2Failed = true
	}
	if *player1NextX == *player2NextX && *player1NextY == *player2NextY {
		player1Failed = true
		player2Failed = true
	}

	if player1Failed && player2Failed {
		s.setMatchVerdict(MatchDraw)
		return
	} else if player1Failed {
		s.setMatchVerdict(Player2Wins)
		return
	} else if player2Failed {
		s.setMatchVerdict(Player1Wins)
		return
	}

	player1.setNewState(player1NextDir, *player1NextX, *player1NextY)
	player2.setNewState(player2NextDir, *player2NextX, *player2NextY)
	// TODO: handle errors
	_ = s.gameArena.markCell(player1.trailID, *player1NextX, *player1NextY)
	_ = s.gameArena.markCell(player2.trailID, *player2NextX, *player2NextY)
}
