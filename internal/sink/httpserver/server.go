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

	"github.com/websanya/muos-observer/internal/artwork"
	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/engine"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/store"
)

// ArtworkResolver provides safe thumbnail lookup and inline data URI generation.
type ArtworkResolver interface {
	ResolveID(ctx context.Context, k artwork.Key) string
	Get(ctx context.Context, id string) ([]byte, string, bool)
	DataURI(ctx context.Context, id string) (string, bool)
}

type serverOptions struct {
	artwork    ArtworkResolver
	raEnabled  bool
	raUsername string
}

// Option configures optional Server integrations.
type Option func(*serverOptions)

// WithArtwork wires a server-side artwork resolver for /api/v1/artwork/{id} and Wrapped SVG embedding.
func WithArtwork(r ArtworkResolver) Option {
	return func(o *serverOptions) {
		o.artwork = r
	}
}

// WithRAInfo exposes RetroAchievements enablement and username in /api/v1/wrapped metadata.
func WithRAInfo(enabled bool, username string) Option {
	return func(o *serverOptions) {
		o.raEnabled = enabled
		o.raUsername = strings.TrimSpace(username)
	}
}

type SnapshotProvider interface {
	LatestSnapshot() model.FleetSnapshot
}

type PushIngester interface {
	IngestPushWithMeta(
		ctx context.Context,
		deviceID string,
		clientSite string,
		clientVersion string,
		status *muos.StatusPayload,
		detail *muos.DetailPayload,
		tracker []muos.TrackerEntry,
	) error
}

// WakeTracePushIngester is an optional extension of PushIngester for engines
// that also accept parsed wake.trace records.
type WakeTracePushIngester interface {
	IngestPushWithWakeTrace(
		ctx context.Context,
		deviceID string,
		clientSite string,
		clientVersion string,
		status *muos.StatusPayload,
		detail *muos.DetailPayload,
		tracker []muos.TrackerEntry,
		wakeRecords []model.WakeTraceRecord,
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
var validClientVersionRe = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)

// Server provides unified /healthz, read-only /api/v1/* (Grafana Infinity), and hardened POST /api/v1/ingest/{device_id}.
// When sinks.http.ingest.listen is set to a separate address, /api/v1/ingest/{device_id} is isolated on its own listener.
type Server struct {
	srv           *http.Server
	handler       http.Handler
	ingestSrv     *http.Server
	ingestHandler http.Handler
}

func New(
	cfg config.HTTPSinkConfig,
	devices []config.DeviceConfig,
	snaps SnapshotProvider,
	ingester PushIngester,
	st *store.Store,
) (*Server, error) {
	return NewWithOptions(cfg, devices, snaps, ingester, st)
}

func NewWithOptions(
	cfg config.HTTPSinkConfig,
	devices []config.DeviceConfig,
	snaps SnapshotProvider,
	ingester PushIngester,
	st *store.Store,
	opts ...Option,
) (*Server, error) {
	var o serverOptions
	for _, fn := range opts {
		if fn != nil {
			fn(&o)
		}
	}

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
			snap := snaps.LatestSnapshot()
			if len(snap.Devices) > 0 && (o.artwork != nil || st != nil) {
				enriched := make(map[string]model.DeviceSnapshot, len(snap.Devices))
				for id, dev := range snap.Devices {
					if dev.Values.ActiveGame != nil && strings.TrimSpace(*dev.Values.ActiveGame) != "" {
						activeName := strings.TrimSpace(*dev.Values.ActiveGame)
						activeSys := ""
						if dev.Values.ActiveSystem != nil {
							activeSys = strings.TrimSpace(*dev.Values.ActiveSystem)
						}
						if o.artwork != nil {
							if artID := o.artwork.ResolveID(r.Context(), artwork.Key{System: activeSys, Name: activeName}); artID != "" {
								idCopy := artID
								dev.Values.ActiveArtworkID = &idCopy
							}
						}
						if st != nil {
							if ach, err := st.LookupGameAchievements(r.Context(), activeSys, "", activeName, ""); err == nil && ach != nil {
								dev.Values.ActiveAchievements = ach
							}
						}
					}
					enriched[id] = dev
				}
				snap.Devices = enriched
			}
			writeJSON(w, http.StatusOK, snap)
		})
		mux.HandleFunc("GET /api/v1/games", func(w http.ResponseWriter, r *http.Request) {
			deviceID := r.URL.Query().Get("device")
			limit := parseLimit(r.URL.Query().Get("limit"), 200)
			games, err := st.ListGames(r.Context(), deviceID, limit)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
				return
			}
			attachGameArtwork(r.Context(), o.artwork, games)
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
			filter := parseWrappedFilter(r, time.Now().UTC())
			wrapped, err := st.WrappedFiltered(r.Context(), filter)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
				return
			}
			attachGameArtwork(r.Context(), o.artwork, wrapped.TopGames)
			attachWrappedRAMeta(wrapped, o.raEnabled, o.raUsername)
			writeJSON(w, http.StatusOK, wrapped)
		})
		mux.HandleFunc("GET /api/v1/battery-lab", func(w http.ResponseWriter, r *http.Request) {
			if st == nil {
				writeJSON(w, http.StatusOK, model.BatteryLabSummary{
					GeneratedAt:       time.Now().UTC().Unix(),
					Last7Nights:       []model.SleepDrainRecord{},
					ExcludedIntervals: []model.SleepDrainRecord{},
				})
				return
			}
			deviceID := strings.TrimSpace(r.URL.Query().Get("device"))
			lab, err := st.BatteryLab(r.Context(), deviceID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
				return
			}
			writeJSON(w, http.StatusOK, lab)
		})
		mux.HandleFunc("GET /api/v1/summary", func(w http.ResponseWriter, r *http.Request) {
			deviceID := strings.TrimSpace(r.URL.Query().Get("device"))
			snap := snaps.LatestSnapshot()
			resp := map[string]any{
				"generated_at": time.Now().UTC().Unix(),
				"observer":     snap.Observer,
				"devices":      snap.Devices,
			}
			if st != nil {
				if wrapped, err := st.WrappedFiltered(r.Context(), store.WrappedFilter{DeviceID: deviceID, Period: "all"}); err == nil {
					attachGameArtwork(r.Context(), o.artwork, wrapped.TopGames)
					attachWrappedRAMeta(wrapped, o.raEnabled, o.raUsername)
					resp["wrapped"] = wrapped
				}
				if lab, err := st.BatteryLab(r.Context(), deviceID); err == nil {
					resp["battery_lab"] = lab
				}
			}
			writeJSON(w, http.StatusOK, resp)
		})
		mux.HandleFunc("GET /api/v1/artwork/{id}", func(w http.ResponseWriter, r *http.Request) {
			if o.artwork == nil {
				http.NotFound(w, r)
				return
			}
			id := r.PathValue("id")
			if !artwork.ValidID(id) {
				http.NotFound(w, r)
				return
			}
			raw, ct, ok := o.artwork.Get(r.Context(), id)
			if !ok || len(raw) == 0 || (ct != "image/jpeg" && ct != "image/png") {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Cache-Control", "private, max-age=3600")
			w.WriteHeader(http.StatusOK)
			// #nosec G705 -- server-reencoded JPEG/PNG thumbnail bytes served with explicit image Content-Type and nosniff
			_, _ = w.Write(raw)
		})
		mux.HandleFunc("GET /{$}", makeStaticHTMLHandler("index.html"))
		mux.HandleFunc("GET /wrapped", makeStaticHTMLHandler("wrapped.html"))
		mux.HandleFunc("GET /wrapped/card.svg", makeWrappedCardSVGHandler(st, snaps, o.artwork, o.raEnabled, o.raUsername))
	}

	if cfg.Metrics.Enabled {
		mux.HandleFunc("GET /metrics", makeMetricsHandler(snaps))
	}

	var ingestSrv *http.Server
	var ingestWrapped http.Handler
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
		ingestFn := makeIngestHandler(authMap, rl, ingester)
		ingestListen := strings.TrimSpace(cfg.Ingest.Listen)
		if ingestListen != "" && ingestListen != strings.TrimSpace(cfg.Listen) {
			ingestMux := http.NewServeMux()
			ingestMux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
				snap := snaps.LatestSnapshot()
				writeJSON(w, http.StatusOK, map[string]any{
					"ok":      snap.Observer.OK == 1,
					"version": snap.Observer.Version,
					"role":    "ingest",
				})
			})
			ingestMux.HandleFunc("POST /api/v1/ingest/{device_id}", ingestFn)
			ingestWrapped = securityHeadersMiddleware(ingestMux)
			ingestSrv = &http.Server{
				Addr:              ingestListen,
				Handler:           ingestWrapped,
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       10 * time.Second,
				WriteTimeout:      15 * time.Second,
				IdleTimeout:       60 * time.Second,
			}
		} else {
			mux.HandleFunc("POST /api/v1/ingest/{device_id}", ingestFn)
		}
	}

	wrapped := securityHeadersMiddleware(mux)
	return &Server{
		handler:       wrapped,
		ingestHandler: ingestWrapped,
		srv: &http.Server{
			Addr:              cfg.Listen,
			Handler:           wrapped,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		ingestSrv: ingestSrv,
	}, nil
}

// Handler exposes the underlying main HTTP handler (useful for httptest in unit tests).
func (s *Server) Handler() http.Handler {
	return s.handler
}

// IngestHandler exposes the dedicated ingest HTTP handler when sinks.http.ingest.listen is configured.
func (s *Server) IngestHandler() http.Handler {
	return s.ingestHandler
}

func makeIngestHandler(authMap map[string]deviceIngestAuth, rl *rateLimiter, ingester PushIngester) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		deviceID := r.PathValue("device_id")
		remoteIP := clientIP(r)

		rejectAuth := func() {
			if !rl.allow("authfail:"+remoteIP, 15) {
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
				return
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		}

		// Constant-time SHA-256 check scoped to device_id (always hash to avoid device enumeration timing).
		auth, exists := authMap[deviceID]
		bearer := extractBearer(r.Header.Get("Authorization"))
		gotHash := sha256.Sum256([]byte(bearer))
		if !exists || bearer == "" || subtle.ConstantTimeCompare(gotHash[:], auth.tokenHash[:]) != 1 {
			rejectAuth()
			return
		}

		if !rl.allow("device:"+deviceID, auth.rateLimitPerMin) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}

		// Dual cap: compressed HTTP body cap + uncompressed gzip-bomb cap.
		r.Body = http.MaxBytesReader(w, r.Body, auth.maxCompressedBytes)
		defer func() { _ = r.Body.Close() }()

		var reader io.Reader = r.Body
		if strings.EqualFold(strings.TrimSpace(r.Header.Get("Content-Encoding")), "gzip") {
			gz, err := gzip.NewReader(r.Body)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_gzip"})
				return
			}
			defer func() { _ = gz.Close() }()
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
			Site          string          `json:"site"`
			ClientVersion json.RawMessage `json:"client_version"`
			Status        json.RawMessage `json:"status"`
			Detail        json.RawMessage `json:"detail"`
			Tracker       json.RawMessage `json:"tracker"`
			WakeTrace     json.RawMessage `json:"wake_trace"`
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

		clientVersion := parseClientVersion(env.ClientVersion)

		wakeRecords := parseWakeTrace(env.WakeTrace)

		var ingestErr error
		if wtIngester, ok := ingester.(WakeTracePushIngester); ok {
			ingestErr = wtIngester.IngestPushWithWakeTrace(r.Context(), deviceID, site, clientVersion, status, detail, tracker, wakeRecords)
		} else {
			ingestErr = ingester.IngestPushWithMeta(r.Context(), deviceID, site, clientVersion, status, detail, tracker)
		}
		if ingestErr != nil {
			switch {
			case errors.Is(ingestErr, engine.ErrIdentityRequired):
				writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "detail_required_for_identity"})
			case errors.Is(ingestErr, engine.ErrIdentityMismatch):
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

func parseClientVersion(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return ""
	}
	v = strings.TrimSpace(v)
	if len(v) > 32 || !validClientVersionRe.MatchString(v) {
		return ""
	}
	return strings.TrimPrefix(v, "v")
}

// parseWakeTrace softly parses the optional wake_trace field of a push envelope.
// Accepts either a JSON array of wake.trace lines ([]string) or a single raw string.
// Missing, null, empty, oversized, or malformed payloads silently yield nil so the
// rest of the ingest (status/detail/tracker) still returns HTTP 202.
func parseWakeTrace(raw json.RawMessage) []model.WakeTraceRecord {
	if len(raw) == 0 || len(raw) > muos.MaxWakeTraceBytes {
		return nil
	}
	var lines []string
	if err := json.Unmarshal(raw, &lines); err == nil {
		if len(lines) == 0 {
			return nil
		}
		records := muos.ParseWakeTraceLines(lines)
		if len(records) == 0 {
			return nil
		}
		return records
	}
	var single string
	if err := json.Unmarshal(raw, &single); err != nil || strings.TrimSpace(single) == "" {
		return nil
	}
	records := muos.ParseWakeTraceRaw(single)
	if len(records) == 0 {
		return nil
	}
	return records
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
	var ingestLn net.Listener
	if s.ingestSrv != nil {
		ingestLn, err = net.Listen("tcp", s.ingestSrv.Addr)
		if err != nil {
			_ = ln.Close()
			return err
		}
	}
	go func() {
		_ = s.srv.Serve(ln)
	}()
	if s.ingestSrv != nil && ingestLn != nil {
		go func() {
			_ = s.ingestSrv.Serve(ingestLn)
		}()
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s == nil {
		return nil
	}
	var firstErr error
	if s.srv != nil {
		if err := s.srv.Shutdown(ctx); err != nil {
			firstErr = err
		}
	}
	if s.ingestSrv != nil {
		if err := s.ingestSrv.Shutdown(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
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
