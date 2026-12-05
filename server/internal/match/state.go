package match

const (
	cellEmpty   int8 = 0
	cellPlayer1 int8 = 1
	cellPlayer2 int8 = 2
)

type matchResult uint8

const (
	MatchOngoing matchResult = iota
	Player1Wins
	Player2Wins
	MatchDraw
)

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

func (s *matchState) isMatchFinished() bool {
	return s.verdict != MatchOngoing
}

func (s *matchState) setMatchVerdict(res matchResult) {
	s.verdict = res
}
