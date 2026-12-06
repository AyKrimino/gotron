package match

import "fmt"

const (
	cellEmpty   int8 = 0
	cellPlayer1 int8 = 1
	cellPlayer2 int8 = 2
	cellPlayer3 int8 = 3
)

type matchResult uint8

const (
	MatchOngoing matchResult = iota
	Player1Wins
	Player2Wins
	Player3Wins
	MatchDraw
)

func (m matchResult) String() string {
	switch m {
	case MatchOngoing:
		return "Match ongoing."
	case Player1Wins:
		return "Player 1 wins."
	case Player2Wins:
		return "Player 2 wins."
	case Player3Wins:
	    return "Player 3 wins."
	case MatchDraw:
		return "Match draw."
	default:
		return ""
	}
}

type matchState struct {
	gameArena *arena
	players   []*player
	verdict   matchResult
}

func newMathState(gameArena *arena, players ...*player) *matchState {
	return &matchState{
		gameArena: gameArena,
		players:   players,
		verdict:   MatchOngoing,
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
		return fmt.Sprintf("Player %d -> (%d, %d)", playerID, p.currX, p.currY)
	}
	return ""
}

func (s *matchState) isMatchFinished() bool {
	return s.verdict != MatchOngoing
}

func (s *matchState) setMatchVerdict(res matchResult) {
	s.verdict = res
}
