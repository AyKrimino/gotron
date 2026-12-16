package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/AyKrimino/gotron/internal/config"
	"github.com/AyKrimino/gotron/internal/match"
)

type contextKey string

const userKey contextKey = "user"

type Server interface {
	Start(ctx context.Context) error
}

type server struct {
	config.ServerConfig
	*http.Server

	manager match.Manager

	mu     sync.RWMutex
	guests []*guestSession
}

func NewServer(serverCfg config.ServerConfig, manager match.Manager) Server {
	s := &server{
		ServerConfig: serverCfg,
		manager:      manager,
		guests:       make([]*guestSession, 0),
	}

	s.Server = &http.Server{
		Addr:              fmt.Sprintf("%s:%d", serverCfg.Server.Host, serverCfg.Server.Port),
		Handler:           s.newRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       1 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	return s
}

type guestSession struct {
	UserID   string `json:"user_id,omitempty"`
	Username string `json:"username"`
	InGame   bool   `json:"in_game,omitempty"`
	MatchID  int    `json:"match_id,omitempty"`
	PlayerID int8   `json:"player_id,omitempty"`

	Token  string    `json:"-"`
	Expiry time.Time `json:"-"`
}

func (g *guestSession) isExpired() bool {
	return g.Expiry.Before(time.Now())
}

func (g *guestSession) isInGame() bool {
	return g.InGame
}

func (g *guestSession) setUserInGame() {
	g.InGame = true
}

func (g *guestSession) validate() error {
	if g.Username == "" {
		return ErrUsernameIsRequired
	}
	return nil
}

type createMatchReq struct {
	PlayersCount int `json:"players_count"`
}

func (s *server) newRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", s.healthHandler)
	mux.Handle(
		"POST /api/v1/players/guest",
		s.removeExpiredGuestsMiddleware(
			http.HandlerFunc(s.createGuestHandler),
		),
	)
	mux.Handle(
		"POST /api/v1/matches",
		s.authMiddleware(
			s.removeExpiredGuestsMiddleware(
				http.HandlerFunc(s.createMatchHandler),
			),
		),
	)
	mux.Handle(
		"POST /api/v1/matches/{id}/join",
		s.authMiddleware(
			s.removeExpiredGuestsMiddleware(
				http.HandlerFunc(
					s.joinMatchHandler,
				),
			),
		),
	)
	mux.Handle(
		"GET /api/v1/matches/{id}",
		s.authMiddleware(
			s.removeExpiredGuestsMiddleware(
				http.HandlerFunc(s.getMatchHandler),
			),
		),
	)

	return s.loggingMiddleware(mux)
}

func (s *server) Start(ctx context.Context) error {
	slog.Info("HTTP Server listening on", "http_addr", s.Addr)

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := s.Shutdown(shutdownCtx); err != nil {
			slog.Error("HTTP server shutdown failed", "error", err)
		}
	}()

	err := s.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *server) createGuestHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	g := &guestSession{}

	if err := json.NewDecoder(r.Body).Decode(g); err != nil {
		slog.Error("error parsing guest", "parsing_error", err.Error())
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if err := g.validate(); err != nil {
		slog.Error("error validating guest", "validation_error", err.Error(), "username", g.Username)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	g.UserID = uuid.NewV4().String()
	g.Token = uuid.NewV4().String()
	g.Expiry = time.Now().Add(5 * time.Minute)
	s.guests = append(s.guests, g)

	http.SetCookie(w, &http.Cookie{
		Name:    "session_token",
		Value:   g.Token,
		Expires: g.Expiry,
	})

	slog.Info("created user", "user_id", g.UserID, "username", g.Username)

	writeJSON(w, http.StatusCreated, g)
}

func (s *server) createMatchHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := r.Context().Value(userKey).(*guestSession)

	c := &createMatchReq{}

	if err := json.NewDecoder(r.Body).Decode(c); err != nil {
		slog.Error("error parsing guest", "parsing_error", err.Error())
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if user.isInGame() {
		slog.Warn("user is already in a game", "user_id", user.UserID)
		http.Error(w, "user is already in a game", http.StatusConflict)
		return
	}

	// TODO: we need a way to mark user ended game when game has been finished
	user.setUserInGame()

	matchID, err := s.manager.CreateMatch(c.PlayersCount)
	if err != nil {
		slog.Error("error creating match", "create_match_error", err.Error())
		if errors.Is(err, match.ErrCannotCreateMatchWhileShuttingDown) {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		if errors.Is(err, match.ErrUnsupportedPlayersCount) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	user.MatchID = matchID
	user.PlayerID = 1 // the player who create the match is the first player

	slog.Info(
		"user created match", "user_id", user.UserID,
		"username", user.Username,
		"match_id", matchID,
	)

	writeJSON(w, http.StatusCreated, map[string]int{"match_id": matchID})
}

func (s *server) joinMatchHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userKey).(*guestSession)

	matchIDStr := r.PathValue("id")
	if matchIDStr == "" {
		slog.Error("error joining match", "match_id_error", "match id is required")
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	matchID, err := strconv.Atoi(matchIDStr)
	if err != nil {
		slog.Error("error joining match", "match_id_error", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if user.isInGame() {
		slog.Warn("user is already in a game", "user_id", user.UserID)
		http.Error(w, "user is already in a game", http.StatusConflict)
		return
	}

	playerID, err := s.manager.JoinMatch(matchID)
	if err != nil {
		slog.Error("error joining match", "join_match_error", err.Error())
		if errors.Is(err, match.ErrCannotJoinMatchWhileShuttingDown) {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		if errors.Is(err, match.ErrMatchNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if errors.Is(err, match.ErrMatchIsNotJoinable) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if errors.Is(err, match.ErrMatchAlreadyFull) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// TODO: we need a way to mark user ended game when game has been finished
	user.setUserInGame()

	user.MatchID = matchID
	user.PlayerID = playerID

	slog.Info(
		"user joined match", "user_id", user.UserID,
		"username", user.Username,
		"match_id", matchID,
	)

	writeJSON(w, http.StatusCreated, map[string]int{"match_id": matchID})
}

func (s *server) getMatchHandler(w http.ResponseWriter, r *http.Request) {
	matchIDStr := r.PathValue("id")
	if matchIDStr == "" {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	matchID, err := strconv.Atoi(matchIDStr)
	if err != nil {
		slog.Error("error fetching match", "match_id_error", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	m, err := s.manager.GetMatch(matchID)
	if err != nil {
		slog.Error("error fetching match", "fetch_match_error", err.Error())
		if errors.Is(err, match.ErrMatchNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	slog.Info("match fetched successfully", "match_id", matchID)

	writeJSON(w, http.StatusOK, m.Details())
}

func (s *server) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("Failed to encode response", "error", err)
	}
}

func (s *server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authToken, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found || authToken == "" {
			slog.Warn("authentication failed", "reason", "missing or invalid bearer token")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		s.mu.RLock()
		for _, g := range s.guests {
			if g.Token == authToken {
				s.mu.RUnlock()
				ctx := context.WithValue(r.Context(), userKey, g)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}

		s.mu.RUnlock()
		slog.Warn(
			"authentication failed",
			"reason", "invalid or expired session token",
			"method", r.Method,
			"path", r.URL.Path,
		)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
}

// TODO: handle this in other way
func (s *server) removeExpiredGuestsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		filtered := s.guests[:0]
		for _, g := range s.guests {
			if g.Expiry.IsZero() || !g.isExpired() {
				filtered = append(filtered, g)
			}
		}

		s.guests = filtered
		s.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}

func (s *server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		slog.Info(
			"HTTP request started",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
		)

		next.ServeHTTP(w, r)

		slog.Info(
			"HTTP request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
			"duration", time.Since(start),
		)
	})
}

var ErrUsernameIsRequired = errors.New("username is required")
