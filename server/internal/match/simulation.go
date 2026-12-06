package match

type playerMove struct {
	player  *player
	nextX   int
	nextY   int
	nextDir direction
	failed  bool
}

func handlePendingCommands(input *inputHandler, moves []playerMove) {
	for {
		select {
		case cmd := <-input.commandCh:
			if !cmd.isValid() {
				continue
			}

			for i := range moves {
				if moves[i].player.trailID == cmd.playerID && !cmd.direction.isOppositeTo(moves[i].player.currDirection) {
					moves[i].nextDir = cmd.direction
					break
				}
			}
		default:
			return
		}
	}
}

func getPlayerMoves(s *matchState, input *inputHandler) []playerMove {
	moves := make([]playerMove, 0, len(s.players))

	for _, p := range s.players {
		moves = append(moves, playerMove{
			player:  p,
			nextDir: p.currDirection,
		})
	}

	handlePendingCommands(input, moves)

	for i := range moves {
		p := moves[i].player

		moves[i].nextX, moves[i].nextY = p.getNextPosition(moves[i].nextDir)
	}

	return moves
}

func checkCollisions(s *matchState, moves []playerMove) {
	for i := range moves {
		move := &moves[i]

		if !s.arena.isInBoundries(move.nextX, move.nextY) {
			move.failed = true
			move.player.alive = false
		}

		if s.arena.isCellOccupied(move.nextX, move.nextY) {
			move.failed = true
			move.player.alive = false
		}
	}

	// collisions between players (players choose the same move at the same time)
	for i := range moves {
		for j := i + 1; j < len(moves); j++ {
			if moves[i].nextX == moves[j].nextX &&
				moves[i].nextY == moves[j].nextY {
				moves[i].failed = true
				moves[i].player.alive = false
				moves[j].failed = true
				moves[j].player.alive = false
			}
		}
	}
}

func applyMoves(s *matchState, moves []playerMove) {
	for _, move := range moves {
		if move.failed {
			continue
		}

		move.player.moveTo(
			move.nextDir,
			move.nextX,
			move.nextY,
		)

		_ = s.arena.markCell(
			move.player.trailID,
			move.nextX,
			move.nextY,
		)
	}
}

func allPlayersFailed(moves []playerMove) bool {
	for _, m := range moves {
		if !m.failed {
			return false
		}
	}
	return true
}

func getWinner(moves []playerMove) *player {
	winner := 0
	p := new(player)

	for _, m := range moves {
		if !m.failed {
			winner++
			p = m.player
		}
	}

	if winner == 1 {
		return p
	}
	return nil
}

// matchEnded returns true only if there is only one surviving player or all the players are dead.
func matchEnded(s *matchState, moves []playerMove) bool {
	if allPlayersFailed(moves) {
		s.setMatchResult(MatchDraw)
		return true
	} else if p := getWinner(moves); p != nil {
		s.setMatchResult(matchResult(p.trailID))
		return true
	}
	return false
}

func simulateOneTick(s *matchState, input *inputHandler) {
	moves := getPlayerMoves(s, input)

	checkCollisions(s, moves)

	applyMoves(s, moves)

	if matchEnded(s, moves) {
		return
	}
}
