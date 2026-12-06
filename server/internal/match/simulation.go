package match

func processPendingCommands(input *inputHandler, player1, player2 *player) (direction, direction) {
	player1Dir := player1.currDirection
	player2Dir := player2.currDirection

	for {
		select {
		case cmd := <-input.commandCh:
			if !cmd.isValid() {
				continue
			}

			switch cmd.playerID {
			case player1.trailID:
				if !cmd.direction.isOppositeTo(player1.currDirection) {
					player1Dir = cmd.direction
				}
			case player2.trailID:
				if !cmd.direction.isOppositeTo(player2.currDirection) {
					player2Dir = cmd.direction
				}
			}

		default:
			return player1Dir, player2Dir
		}
	}
}

// TODO: handle more than 2 players
func simulateOneTick(s *matchState, input *inputHandler) {
	var (
		player1       = s.getPlayerByID(cellPlayer1)
		player2       = s.getPlayerByID(cellPlayer2)
		player1Failed = false
		player2Failed = false
	)
	player1NextDir, player2NextDir := processPendingCommands(input, player1, player2)

	player1NextX, player1NextY := player1.getNextPosition(player1NextDir)
	player2NextX, player2NextY := player2.getNextPosition(player2NextDir)

	if !s.gameArena.isInBoundries(player1NextX, player1NextY) {
		player1Failed = true
	}
	if !s.gameArena.isInBoundries(player2NextX, player2NextY) {
		player2Failed = true
	}
	if s.gameArena.isCellOccupied(player1NextX, player1NextY) {
		player1Failed = true
	}
	if s.gameArena.isCellOccupied(player2NextX, player2NextY) {
		player2Failed = true
	}
	if player1NextX == player2NextX && player1NextY == player2NextY {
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

	player1.setNewState(player1NextDir, player1NextX, player1NextY)
	player2.setNewState(player2NextDir, player2NextX, player2NextY)
	// TODO: handle errors
	_ = s.gameArena.markCell(player1.trailID, player1NextX, player1NextY)
	_ = s.gameArena.markCell(player2.trailID, player2NextX, player2NextY)
}
