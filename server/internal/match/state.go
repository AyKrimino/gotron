package match

import "fmt"

const (
	cellEmpty int8 = 0
)

type matchResult uint8

const (
	MatchWaiting matchResult = iota
	MatchReady
	MatchOngoing
	MatchWon
	MatchDraw
	MatchStopped
)

func (m matchResult) String() string {
	switch m {
	case MatchWaiting:
		return "waiting"
	case MatchReady:
		return "ready"
	case MatchOngoing:
		return "ongoing"
	case MatchWon:
		return "won"
	case MatchDraw:
		return "draw"
	case MatchStopped:
		return "stopped"
	default:
		return ""
	}
}

type matchState struct {
	arena     *arena
	players   []*player
	result    matchResult
	winnerID  int8
	tickCount int
}

func newMatchState(arena *arena, players ...*player) *matchState {
	return &matchState{
		arena:   arena,
		players: players,
		result:  MatchWaiting,
	}
}

func copyGrid(grid [][]int8) [][]int8 {
	result := make([][]int8, len(grid))

	for i := range grid {
		result[i] = make([]int8, len(grid[i]))
		copy(result[i], grid[i])
	}

	return result
}

func (s *matchState) details() MatchDetails {
	details := MatchDetails{
		Status: s.result.String(),
		Tick:   s.tickCount,
		Arena: ArenaDetails{
			Width:  s.arena.width,
			Height: s.arena.height,
			Grid:   copyGrid(s.arena.grid),
		},
		Players:          make([]PlayerDetails, 0, len(s.players)),
		MaxPlayersCount:  len(s.players),
	}

	if s.result == MatchWon {
		winnerID := s.winnerID
		details.WinnerID = &winnerID
	}

	for _, p := range s.players {
		details.Players = append(details.Players, PlayerDetails{
			ID:        p.trailID,
			X:         p.currX,
			Y:         p.currY,
			Direction: p.currDirection,
			Alive:     p.alive,
			Joined:    p.joined,
		})
		if p.joined {
			details.CurrPlayersCount++
		}
	}

	return details
}

func (s *matchState) getPlayerByID(playerID int8) *player {
	for _, p := range s.players {
		if playerID == p.trailID {
			return p
		}
	}
	return nil
}

func (s *matchState) allPlayersJoined() bool {
	for _, p := range s.players {
		if !p.joined {
			return false
		}
	}
	return true
}

func (s *matchState) getPlayerState(playerID int8) string {
	p := s.getPlayerByID(playerID)
	if p != nil {
		status := "Alive"
		if !p.alive {
			status = "Eliminated"
		}

		return fmt.Sprintf("Player %d -> (%d, %d) [%s]", playerID, p.currX, p.currY, status)
	}
	return ""
}

func (s *matchState) isMatchFinished() bool {
	return s.result != MatchOngoing
}

func (s *matchState) isMatchStopped() bool {
	return s.result == MatchStopped
}

func (s *matchState) isMatchReady() bool {
	return s.result == MatchReady
}

func (s *matchState) isMatchWaiting() bool {
	return s.result == MatchWaiting
}

func (s *matchState) isMatchRunning() bool {
	return s.result == MatchOngoing
}

func (s *matchState) setMatchOngoing() {
	s.result = MatchOngoing
}

func (s *matchState) setMatchReady() {
	s.result = MatchReady
}

func (s *matchState) setMatchStopped() {
	s.result = MatchStopped
}

func (s *matchState) setMatchResult(res matchResult) {
	s.result = res
}

func (s *matchState) setMatchWinner(p *player) {
	s.result = MatchWon
	s.winnerID = p.trailID
}

func (s *matchState) getMatchWinner() *player {
	if s.result != MatchWon {
		return nil
	}

	return s.getPlayerByID(s.winnerID)
}
