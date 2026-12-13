package match

import "fmt"

const (
	cellEmpty int8 = 0
)

type matchResult uint8

const (
	MatchReady matchResult = iota
	MatchOngoing
	Player1Wins
	Player2Wins
	MatchDraw
	MatchStopped
)

func (m matchResult) String() string {
	switch m {
	case MatchReady:
		return "Match ready."
	case MatchOngoing:
		return "Match ongoing."
	case Player1Wins:
		return "Player 1 wins."
	case Player2Wins:
		return "Player 2 wins."
	case MatchDraw:
		return "Match draw."
	case MatchStopped:
		return "Match stopped."
	default:
		return ""
	}
}

type matchState struct {
	arena   *arena
	players []*player
	result  matchResult
}

func newMatchState(arena *arena, players ...*player) *matchState {
	return &matchState{
		arena:   arena,
		players: players,
		result:  MatchReady,
	}
}

func (s *matchState) getPlayerByID(playerID int8) *player {
	for _, p := range s.players {
		if playerID == p.trailID {
			return p
		}
	}
	return nil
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

func (s *matchState) isMatchRunning() bool {
	return s.result == MatchOngoing
}

func (s *matchState) setMatchOngoing() {
	s.result = MatchOngoing
}

func (s *matchState) setMatchStopped() {
	s.result = MatchStopped
}

func (s *matchState) setMatchResult(res matchResult) {
	s.result = res
}
