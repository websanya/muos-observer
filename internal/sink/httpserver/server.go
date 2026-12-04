package httpserver

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/engine"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/store"
)

type SnapshotProvider interface {
	LatestSnapshot() model.FleetSnapshot
}

type PushIngester interface {
	IngestPush(
		ctx context.Context,
		deviceID string,
		clientSite string,
		status *muos.StatusPayload,
		detail *muos.DetailPayload,
		tracker []muos.TrackerEntry,
	) error
}

type deviceIngestAuth struct {
	tokenHash            [32]byte
	maxCompressedBytes   int64
	maxUncompressedBytes int64
	rateLimitPerMin      int
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string]*tokenBucket)}
}

func (rl *rateLimiter) allow(key string, perMin int) bool {
	if perMin <= 0 {
		return true
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok {
		// Prevent unbounded map growth under random IP floods.
		if len(rl.buckets) > 4096 {
			for k, v := range rl.buckets {
				if now.Sub(v.last) > 5*time.Minute {
					delete(rl.buckets, k)
				}
			}
		}
		rl.buckets[key] = &tokenBucket{tokens: float64(perMin - 1), last: now}
		return true
	}

	elapsed := now.Sub(b.last).Minutes()
	b.tokens += elapsed * float64(perMin)
	if b.tokens > float64(perMin) {
		b.tokens = float64(perMin)
	}
	b.last = now
	if b.tokens < 1.0 {
		return false
	}
	b.tokens -= 1.0
	return true
}

var validSiteRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)

// Server provides unified /healthz, read-only /api/v1/* (Grafana Infinity), and hardened POST /api/v1/ingest/{device_id}.
type Server struct {
	srv     *http.Server
	handler http.Handler
}

func New(
	cfg config.HTTPSinkConfig,
	devices []config.DeviceConfig,
	snaps SnapshotProvider,
	ingester PushIngester,
	st *store.Store,
) (*Server, error) {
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

	if cfg.Ingest.Enabled && ingester != nil {
		authMap := make(map[string]deviceIngestAuth)
		for _, d := range devices {
			if !d.Push.Enabled {
				continue
			}
			tok, err := d.Push.ResolveToken()
			if err != nil {
				return nil, err
			}
			authMap[d.ID] = deviceIngestAuth{
				tokenHash:            sha256.Sum256([]byte(tok)),
				maxCompressedBytes:   d.Push.MaxCompressedBytes,
				maxUncompressedBytes: d.Push.MaxUncompressedBytes,
				rateLimitPerMin:      d.Push.RateLimitPerMin,
			}
		}
		rl := newRateLimiter()
		mux.HandleFunc("POST /api/v1/ingest/{device_id}", makeIngestHandler(authMap, rl, ingester))
	}

	wrapped := securityHeadersMiddleware(mux)
	return &Server{
		handler: wrapped,
		srv: &http.Server{
			Addr:              cfg.Listen,
			Handler:           wrapped,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}, nil
}

// Handler exposes the underlying HTTP handler (useful for httptest in unit tests).
func (s *Server) Handler() http.Handler {
	return s.handler
}

func makeIngestHandler(authMap map[string]deviceIngestAuth, rl *rateLimiter, ingester PushIngester) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		deviceID := r.PathValue("device_id")
		remoteIP := clientIP(r)

		// Strict auth failure rate limit per IP (defense against token brute force).
		auth, exists := authMap[deviceID]
		if !exists {
			if !rl.allow("authfail:"+remoteIP, 15) {
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
				return
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}

		// Constant-time SHA-256 comparison of Bearer token scoped to this specific device_id.
		bearer := extractBearer(r.Header.Get("Authorization"))
		gotHash := sha256.Sum256([]byte(bearer))
		if bearer == "" || subtle.ConstantTimeCompare(gotHash[:], auth.tokenHash[:]) != 1 {
			if !rl.allow("authfail:"+remoteIP, 15) {
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
				return
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}

		if !rl.allow("device:"+deviceID, auth.rateLimitPerMin) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}

		// Dual cap: compressed HTTP body cap + uncompressed gzip-bomb cap.
		r.Body = http.MaxBytesReader(w, r.Body, auth.maxCompressedBytes)
		defer r.Body.Close()

		var reader io.Reader = r.Body
		if strings.EqualFold(strings.TrimSpace(r.Header.Get("Content-Encoding")), "gzip") {
			gz, err := gzip.NewReader(r.Body)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_gzip"})
				return
			}
			defer gz.Close()
			reader = gz
		}

		raw, err := io.ReadAll(io.LimitReader(reader, auth.maxUncompressedBytes+1))
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "payload_too_large"})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_body"})
			return
		}
		if int64(len(raw)) > auth.maxUncompressedBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "payload_too_large"})
			return
		}

		var env struct {
			Site    string          `json:"site"`
			Status  json.RawMessage `json:"status"`
			Detail  json.RawMessage `json:"detail"`
			Tracker json.RawMessage `json:"tracker"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}

		site := strings.TrimSpace(env.Site)
		if site != "" && !validSiteRe.MatchString(site) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid_site"})
			return
		}
		if len(env.Status) == 0 || string(env.Status) == "null" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "missing_status"})
			return
		}

		status, err := muos.ParseStatus(env.Status)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid_status"})
			return
		}

		var detail *muos.DetailPayload
		if len(env.Detail) > 0 && string(env.Detail) != "null" {
			detail, err = muos.ParseDetail(env.Detail)
			if err != nil {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid_detail"})
				return
			}
		}

		var tracker []muos.TrackerEntry
		if len(env.Tracker) > 0 && string(env.Tracker) != "null" {
			tracker, err = muos.ParseTracker(env.Tracker)
			if err != nil {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid_tracker"})
				return
			}
		}

		if err := ingester.IngestPush(r.Context(), deviceID, site, status, detail, tracker); err != nil {
			switch {
			case errors.Is(err, engine.ErrIdentityRequired):
				writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "detail_required_for_identity"})
			case errors.Is(err, engine.ErrIdentityMismatch):
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "identity_mismatch"})
			default:
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ingest_rejected"})
			}
			return
		}

		writeJSON(w, http.StatusAccepted, map[string]any{
			"ok":        true,
			"device_id": deviceID,
		})
	}
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func extractBearer(header string) string {
	parts := strings.SplitN(strings.TrimSpace(header), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.srv.Addr)
	if err != nil {
		return err
	}
	go func() {
		if err := s.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// Lifecycle managed by caller shutdown.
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
