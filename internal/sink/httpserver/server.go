package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/store"
)

type SnapshotProvider interface {
	LatestSnapshot() model.FleetSnapshot
}

// Server provides unified /healthz and read-only /api/v1/* endpoints for Grafana Infinity.
type Server struct {
	srv *http.Server
}

func New(cfg config.HTTPSinkConfig, snaps SnapshotProvider, st *store.Store) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		snap := snaps.LatestSnapshot()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      snap.Observer.OK == 1,
			"version": snap.Observer.Version,
			"at":      snap.At,
			"devices": len(snap.Devices),
		})
	})

	if cfg.API.Enabled {
		mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, snaps.LatestSnapshot())
		})
		mux.HandleFunc("GET /api/v1/games", func(w http.ResponseWriter, r *http.Request) {
			deviceID := r.URL.Query().Get("device")
			limit := parseLimit(r.URL.Query().Get("limit"), 200)
			games, err := st.ListGames(r.Context(), deviceID, limit)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
				return
			}
			writeJSON(w, http.StatusOK, games)
		})
		mux.HandleFunc("GET /api/v1/sessions", func(w http.ResponseWriter, r *http.Request) {
			deviceID := r.URL.Query().Get("device")
			limit := parseLimit(r.URL.Query().Get("limit"), 200)
			sessions, err := st.ListSessions(r.Context(), deviceID, limit)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
				return
			}
			writeJSON(w, http.StatusOK, sessions)
		})
		mux.HandleFunc("GET /api/v1/wrapped", func(w http.ResponseWriter, r *http.Request) {
			deviceID := r.URL.Query().Get("device")
			wrapped, err := st.Wrapped(r.Context(), deviceID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
				return
			}
			writeJSON(w, http.StatusOK, wrapped)
		})
	}

	return &Server{
		srv: &http.Server{
			Addr:              cfg.Listen,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.srv.Addr)
	if err != nil {
		return err
	}
	go func() {
		if err := s.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// Logged by caller lifecycle if needed.
		}
	}()
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s == nil || s.srv == nil {
		return nil
	}
	return s.srv.Shutdown(ctx)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func parseLimit(raw string, def int) int {
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	if n > 1000 {
		return 1000
	}
	return n
}
