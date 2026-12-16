package match

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

func startMatchLoop(ctx context.Context, sess *matchSession, matchID, tickRate int) {
	sess.mu.Lock()
	defer sess.mu.Unlock()

	ticker := time.NewTicker(time.Second / time.Duration(tickRate))
	defer ticker.Stop()

	for {
		if ctx.Err() != nil {
			sess.state.setMatchStopped()
			slog.Info("Match stopped", "matchID", matchID)
			return
		}

		select {
		case <-ctx.Done():
			sess.state.setMatchStopped()
			slog.Info("Match stopped", "matchID", matchID)
			return
		case <-ticker.C:
			if sess.state.isMatchFinished() {
				slog.Info(fmt.Sprintf("Match %d ended.", matchID))
				slog.Info(fmt.Sprintf("Match %d/%s", matchID, sess.state.result.String()))
				return
			}
			simulateOneTick(sess.state, sess.input)
			sess.state.tickCount++

			for _, p := range sess.state.players {
				slog.Info(fmt.Sprintf("Match %d/Tick %d: %s", matchID, sess.state.tickCount, sess.state.getPlayerState(p.trailID)))
			}
		}
	}
}
