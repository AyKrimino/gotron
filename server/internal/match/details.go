package match

type MatchDetails struct {
	Status           string          `json:"status"`
	Tick             int             `json:"tick"`
	WinnerID         *int8           `json:"winner_id,omitempty"`
	Arena            ArenaDetails    `json:"arena"`
	Players          []PlayerDetails `json:"players"`
	MaxPlayersCount  int             `json:"max_players_count"`
	CurrPlayersCount int             `json:"curr_players_count"`
}

type ArenaDetails struct {
	Width  int      `json:"width"`
	Height int      `json:"height"`
	Grid   [][]int8 `json:"grid"`
}

type PlayerDetails struct {
	ID        int8      `json:"id"`
	X         int       `json:"x"`
	Y         int       `json:"y"`
	Direction Direction `json:"direction"`
	Alive     bool      `json:"alive"`
	Joined    bool      `json:"joined"`
}
