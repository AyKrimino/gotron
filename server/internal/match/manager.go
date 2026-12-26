package match

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"sync"

	"github.com/AyKrimino/gotron/internal/config"
)

type matchSession struct {
	mu    sync.Mutex
	state *matchState
	input *inputHandler
}

func (m *matchSession) Details() MatchDetails {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.state.details()
}

type Manager interface {
	Run(ctx context.Context)
	CreateMatch(playersCount int) (int, error)
	JoinMatch(matchID int) (int8, error)
	CancelMatch(matchID int) error
	SubmitCommand(matchID int, playerID int8, dir Direction) error
	GetMatch(matchID int) (*matchSession, error)
	GetMatches() map[int]*matchSession
	StopMatch(matchID int) (*matchSession, error)
	StopAllRunningMatches() error
}

type manager struct {
	config.ServerConfig
	config.GameConfig

	matchCh chan int

	mu           sync.RWMutex
	matches      map[int]*matchSession
	shuttingDown bool
	wg           sync.WaitGroup
}

func NewManager(serverCfg config.ServerConfig, gameCfg config.GameConfig) Manager {
	return &manager{
		matches:      make(map[int]*matchSession, 0),
		ServerConfig: serverCfg,
		GameConfig:   gameCfg,
		matchCh:      make(chan int, 100),
		shuttingDown: false,
	}
}

func (m *manager) getNextMatchID() int {
	mx := -1

	for id := range m.matches {
		if id > mx {
			mx = id
		}
	}

	return mx + 1
}

func (m *manager) GetMatch(matchID int) (*matchSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	match, ok := m.matches[matchID]
	if !ok {
		return nil, ErrMatchNotFound
	}

	return match, nil
}

func (m *manager) GetMatches() map[int]*matchSession {
	m.mu.RLock()
	defer m.mu.RUnlock()

	matches := make(map[int]*matchSession)

	maps.Copy(matches, m.matches)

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
		match.mu.Lock()
		if match.state.isMatchRunning() {
			match.state.setMatchStopped()
		}
		match.mu.Unlock()
	}

	return nil
}

func (m *manager) SubmitCommand(matchID int, playerID int8, dir Direction) error {
	match, err := m.GetMatch(matchID)
	if err != nil {
		return err
	}

	// no need to lock the match session here, as it is already locked in startMatchLoop
	match.input.submitCommand(command{playerID: playerID, direction: dir})

	return nil
}

func (m *manager) JoinMatch(matchID int) (int8, error) {
	m.mu.RLock()
	if m.shuttingDown {
		m.mu.RUnlock()
		return -1, ErrCannotJoinMatchWhileShuttingDown
	}
	m.mu.RUnlock()

	var playerID int8 = -1

	match, err := m.GetMatch(matchID)
	if err != nil {
		return playerID, err
	}

	match.mu.Lock()
	defer match.mu.Unlock()
	if !match.state.isMatchWaiting() {
		return playerID, ErrMatchIsNotJoinable
	}
	if match.state.allPlayersJoined() {
		return playerID, ErrMatchAlreadyFull
	}

	for _, p := range match.state.players {
		if !p.joined { // assign new player to the first player slot (not joined yet)
			p.setPlayerJoined()
			playerID = p.trailID
			slog.Info(fmt.Sprintf("Player %d joined Match %d", p.trailID, matchID))
			break
		}
	}

	if match.state.allPlayersJoined() {
		match.state.setMatchReady()

		m.matchCh <- matchID
	}

	return playerID, nil
}

func (m *manager) CancelMatch(matchID int) error {
	m.mu.RLock()
	if m.shuttingDown {
		m.mu.RUnlock()
		return ErrCannotCancelMatchWhileShuttingDown
	}
	m.mu.RUnlock()

	match, err := m.GetMatch(matchID)
	if err != nil {
		return err
	}

	match.mu.Lock()
	defer match.mu.Unlock()
	if !match.state.isMatchWaiting() {
		if match.state.isMatchReady() {
			return ErrCannotCancelMatchInReadyState
		}
		if match.state.isMatchFinished() {
			return ErrCannotCancelMatchInFinishedState
		}
		if match.state.isMatchRunning() {
			return ErrCannotCancelMatchInRunningState
		}
		return ErrCannotCancelMatch
	}

	match.state.setMatchStopped()

	return nil
}

func (m *manager) CreateMatch(playersCount int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shuttingDown {
		return -1, ErrCannotCreateMatchWhileShuttingDown
	}

	matchID := m.getNextMatchID()
	slog.Info(fmt.Sprintf("Match %d created", matchID))

	players := make([]*player, playersCount)
	spawnCfg := m.GetSpawnConfig(playersCount)
	if spawnCfg == nil {
		return matchID, ErrUnsupportedPlayersCount
	}
	spawnPositions := spawnCfg.Positions

	for i := range playersCount {
		players[i] = newPlayer(
			int8(i+1),
			Direction(spawnPositions[i].Direction),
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
	players[0].setPlayerJoined() // First player is the player who created the match

	gameArena := newArena(m.Game.Arena.Rows, m.Game.Arena.Cols, players...)

	session := &matchSession{
		state: newMatchState(gameArena, players...),
		input: newInputHandler(),
	}

	m.matches[matchID] = session

	return matchID, nil
}

func (m *manager) Run(ctx context.Context) {
	for {
		select {
		case matchID := <-m.matchCh:
			sess, err := m.GetMatch(matchID)
			if err != nil {
				continue
			}

			sess.mu.Lock()
			isMatchReady := sess.state.isMatchReady()
			sess.mu.Unlock()

			if isMatchReady {
				sess.mu.Lock()
				sess.state.setMatchOngoing()
				sess.mu.Unlock()

				m.wg.Go(func() {
					startMatchLoop(ctx, sess, matchID, m.Server.TickRate)
				})
			}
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
