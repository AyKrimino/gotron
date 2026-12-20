package match

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

func startMatchLoop(ctx context.Context, sess *matchSession, matchID, tickRate int) {
	ticker := time.NewTicker(time.Second / time.Duration(tickRate))
	defer ticker.Stop()

	for {
		if ctx.Err() != nil {
			sess.mu.Lock()
			sess.state.setMatchStopped()
			sess.mu.Unlock()

			slog.Info("Match stopped", "matchID", matchID)
			return
		}

		select {
		case <-ctx.Done():
			sess.mu.Lock()
			sess.state.setMatchStopped()
			sess.mu.Unlock()

			slog.Info("Match stopped", "matchID", matchID)
			return
		case <-ticker.C:
			sess.mu.Lock()
			isMatchFinished := sess.state.isMatchFinished()
			sess.mu.Unlock()

			if isMatchFinished {
				slog.Info(fmt.Sprintf("Match %d ended.", matchID))
				sess.mu.Lock()
				slog.Info(fmt.Sprintf("Match %d/%s", matchID, sess.state.result.String()))
				sess.mu.Unlock()
				return
			}

			sess.mu.Lock()
			simulateOneTick(sess.state, sess.input)
			sess.state.tickCount++
			for _, p := range sess.state.players {
				slog.Info(fmt.Sprintf("Match %d/Tick %d: %s", matchID, sess.state.tickCount, sess.state.getPlayerState(p.trailID)))
			}
			sess.mu.Unlock()
		}
	}
}
