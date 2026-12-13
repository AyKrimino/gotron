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
		return "Match waiting."
	case MatchReady:
		return "Match ready."
	case MatchOngoing:
		return "Match ongoing."
	case MatchWon:
		return "Match won."
	case MatchDraw:
		return "Match draw."
	case MatchStopped:
		return "Match stopped."
	default:
		return ""
	}
}

type matchState struct {
	arena    *arena
	players  []*player
	result   matchResult
	winnerID int8
}

func newMatchState(arena *arena, players ...*player) *matchState {
	return &matchState{
		arena:   arena,
		players: players,
		result:  MatchWaiting,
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
