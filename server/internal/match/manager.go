package match

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/AyKrimino/gotron/internal/config"
)

type matchSession struct {
	mu    sync.Mutex
	state *matchState
	input *inputHandler
}

type Mangerer interface {
	Run()
	CreateMatch(playersCount int) int
	SubmitCommand(matchID int, playerID int8, dir direction) error
}

type manager struct {
	config.ServerConfig
	config.GameConfig

	mu      sync.RWMutex
	matches []*matchSession
}

func NewManager(serverCfg config.ServerConfig, gameCfg config.GameConfig) Mangerer {
	return &manager{
		matches:      make([]*matchSession, 0),
		ServerConfig: serverCfg,
		GameConfig:   gameCfg,
	}
}

func (m *manager) SubmitCommand(matchID int, playerID int8, dir direction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if matchID < 0 || matchID >= len(m.matches) {
		return ErrMatchNotFound
	}

	m.matches[matchID].input.submitCommand(command{playerID: playerID, direction: dir})
	return nil
}

func (m *manager) CreateMatch(playersCount int) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	matchID := len(m.matches)
	slog.Info(fmt.Sprintf("Match %d created", matchID))

	players := make([]*player, playersCount)
	spawnPositions := m.GameConfig.GetSpawnConfig(playersCount).Positions

	for i := range playersCount {
		players[i] = newPlayer(
			int8(i+1),
			direction(spawnPositions[i].Direction),
			spawnPositions[i].X,
			spawnPositions[i].Y,
		)

		slog.Info(fmt.Sprintf(
			"Match %d/Player %d: (%d, %d), facing %s.",
			matchID,
			players[i].trailID,
			players[i].currX,
			players[i].currY,
			players[i].currDirection,
		))
	}

	gameArena := newArena(m.Game.Arena.Rows, m.Game.Arena.Cols, players...)

	session := &matchSession{
		state: newMatchState(gameArena, players...),
		input: newInputHandler(),
	}

	m.matches = append(
		m.matches,
		session,
	)

	return matchID
}

func (m *manager) Run() {
	for {
		m.mu.RLock()
		for i, sess := range m.matches {
			sess.mu.Lock()
			if sess.state.isMatchReady() {
				sess.state.setMatchOngoing()

				go func(s *matchSession, matchID int) {
					startMatchLoop(s, matchID, m.Server.TickRate)
				}(sess, i)
			}
			sess.mu.Unlock()
		}
		m.mu.RUnlock()
	}
}
