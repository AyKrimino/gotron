package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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
	httpServer := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", serverCfg.Server.Host, serverCfg.Server.Port),
		Handler:           newRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       1 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	return &server{
		ServerConfig: serverCfg,
		manager:      manager,
		Server:       httpServer,
	}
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

func newRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", healthHandler)
	mux.HandleFunc("POST /api/v1/players/guest", guestHandler)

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

func guestHandler(w http.ResponseWriter, r *http.Request) {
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

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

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
