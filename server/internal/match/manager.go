package match

import (
	"context"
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

type Manager interface {
	Run(ctx context.Context)
	CreateMatch(playersCount int) (int, error)
	SubmitCommand(matchID int, playerID int8, dir direction) error
	GetMatch(matchID int) (*matchSession, error)
	GetMatches() []*matchSession
	StopMatch(matchID int) (*matchSession, error)
	StopAllRunningMatches() error
}

type manager struct {
	config.ServerConfig
	config.GameConfig

	matchCh chan int

	mu           sync.RWMutex
	matches      []*matchSession
	shuttingDown bool
	wg           sync.WaitGroup
}

func NewManager(serverCfg config.ServerConfig, gameCfg config.GameConfig) Manager {
	return &manager{
		matches:      make([]*matchSession, 0),
		ServerConfig: serverCfg,
		GameConfig:   gameCfg,
		matchCh:      make(chan int, 100),
		shuttingDown: false,
	}
}

func (m *manager) GetMatch(matchID int) (*matchSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if matchID < 0 || matchID >= len(m.matches) {
		return nil, ErrMatchNotFound
	}

	return m.matches[matchID], nil
}

func (m *manager) GetMatches() []*matchSession {
	m.mu.RLock()
	defer m.mu.RUnlock()

	matches := make([]*matchSession, len(m.matches))
	copy(matches, m.matches)

	return matches
}

func (m *manager) StopMatch(matchID int) (*matchSession, error) {
	match, err := m.GetMatch(matchID)
	if err != nil {
		return nil, err
	}

	match.mu.Lock()
	defer match.mu.Unlock()

	match.state.setMatchStopped()

	return match, nil
}

func (m *manager) StopAllRunningMatches() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, match := range m.matches {
		if match.state.isMatchRunning() {
			match.state.setMatchStopped()
		}
	}

	return nil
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

func (m *manager) CreateMatch(playersCount int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shuttingDown {
		return -1, ErrCannotCreateMatchWhileShuttingDown
	}

	matchID := len(m.matches)
	slog.Info(fmt.Sprintf("Match %d created", matchID))

	players := make([]*player, playersCount)
	spawnPositions := m.GameConfig.GetSpawnConfig(playersCount).Positions
	if spawnPositions == nil {
		return matchID, ErrUnsupportedPlayersCount
	}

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

	m.matchCh <- matchID

	return matchID, nil
}

func (m *manager) Run(ctx context.Context) {
	for {
		select {
		case matchID := <-m.matchCh:
			m.mu.RLock()

			if matchID < 0 || matchID >= len(m.matches) {
				m.mu.RUnlock()
				continue
			}

			sess := m.matches[matchID]
			if sess.state.isMatchReady() {
				sess.state.setMatchOngoing()

				m.wg.Go(func() {
					startMatchLoop(sess, matchID, m.Server.TickRate)
				})
			}

			m.mu.RUnlock()
		case <-ctx.Done():
			slog.Info("Shutdown signal received")

			m.mu.Lock()
			m.shuttingDown = true
			m.mu.Unlock()

			m.wg.Wait()

			slog.Info("All matches stopped")
			return
		}
	}
}
