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

type matchDetails struct {
	Result   string          `json:"result"`
	WinnerID *int8           `json:"winner_id,omitempty"`
	Arena    arenaDetails    `json:"arena"`
	Players  []playerDetails `json:"players"`
}

type arenaDetails struct {
	Width  int      `json:"width"`
	Height int      `json:"height"`
	Grid   [][]int8 `json:"grid"`
}

type playerDetails struct {
	ID        int8   `json:"id"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Direction string `json:"direction"`
	Alive     bool   `json:"alive"`
	Joined    bool   `json:"joined"`
}

func copyGrid(grid [][]int8) [][]int8 {
	result := make([][]int8, len(grid))

	for i := range grid {
		result[i] = make([]int8, len(grid[i]))
		copy(result[i], grid[i])
	}

	return result
}

func (s *matchState) details() matchDetails {
	details := matchDetails{
		Result: s.result.String(),
		Arena: arenaDetails{
			Width:  s.arena.width,
			Height: s.arena.height,
			Grid:   copyGrid(s.arena.grid),
		},
		Players: make([]playerDetails, 0, len(s.players)),
	}

	if s.result == MatchWon {
		winnerID := s.winnerID
		details.WinnerID = &winnerID
	}

	for _, p := range s.players {
		details.Players = append(details.Players, playerDetails{
			ID:        p.trailID,
			X:         p.currX,
			Y:         p.currY,
			Direction: p.currDirection.String(),
			Alive:     p.alive,
			Joined:    p.joined,
		})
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
