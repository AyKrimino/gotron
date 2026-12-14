package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/AyKrimino/gotron/internal/config"
	"github.com/AyKrimino/gotron/internal/match"
)

type Server interface {
	Start(ctx context.Context) error
}

type server struct {
	config.ServerConfig
	*http.Server

	manager match.Manager
}

func NewServer(serverCfg config.ServerConfig, manager match.Manager) Server {
	s := &server{
		ServerConfig: serverCfg,
		manager:      manager,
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

type guest struct {
	Username string `json:"username"`
}

func (g *guest) validate() error {
	if g.Username == "" {
		return ErrUsernameIsRequired
	}
	return nil
}

type createMatchReq struct {
	Username     string `json:"username"`
	PlayersCount int    `json:"players_count"`
}

type joinMatchReq struct {
	Username string `json:"username"`
}

func (s *server) newRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", s.healthHandler)
	mux.HandleFunc("POST /api/v1/players/guest", s.createGuestHandler)
	mux.HandleFunc("POST /api/v1/matches", s.createMatchHandler)
	mux.HandleFunc("POST /api/v1/matches/{id}/join", s.joinMatchHandler)
	mux.HandleFunc("GET	/api/v1/matches/{id}", s.getMatchHandler)

	return loggingMiddleware(mux)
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
	g := &guest{}

	if err := json.NewDecoder(r.Body).Decode(g); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if err := g.validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// TODO: add creation logic

	writeJSON(w, http.StatusCreated, g)
}

func (s *server) createMatchHandler(w http.ResponseWriter, r *http.Request) {
	c := &createMatchReq{}

	if err := json.NewDecoder(r.Body).Decode(c); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// TODO: check user/guest existence before creating match

	matchID, err := s.manager.CreateMatch(c.PlayersCount)
	if err != nil {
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

	writeJSON(w, http.StatusCreated, map[string]int{"match_id": matchID})
}

func (s *server) joinMatchHandler(w http.ResponseWriter, r *http.Request) {
	j := &joinMatchReq{}

	matchIDStr := r.PathValue("id")
	if matchIDStr == "" {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	matchID, err := strconv.Atoi(matchIDStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(j); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// TODO: check user/guest existence before creating match
	err = s.manager.JoinMatch(matchID)
	if err != nil {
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	m, err := s.manager.GetMatch(matchID)
	if err != nil {
		if errors.Is(err, match.ErrMatchNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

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

func loggingMiddleware(next http.Handler) http.Handler {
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
