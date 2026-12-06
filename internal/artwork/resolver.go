package artwork

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/gamematch"
)

const (
	maxPixelCount        int64 = 16_777_216 // 16 MP cap to stop tall/wide decompression bombs
	maxMemoryEntries           = 512
	maxMemoryBytes             = 16 << 20 // 16 MiB cap for in-memory thumbnail cache
	maxMissCache               = 4096
	missTTL                    = 5 * time.Minute
	raMissingPlaceholder       = "/Images/000001.png"
)

var (
	hex16Re = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

// Key identifies a game for artwork lookup.
type Key struct {
	System  string
	GameKey string
	Name    string
	Path    string
}

type cachedBlob struct {
	data        []byte
	contentType string
}

// Resolver serves, caches, and downscales game artwork thumbnails from local muOS catalogues,
// remote RetroAchievements downloads, or generated demo artwork.
type Resolver struct {
	cfg       config.ArtworkConfig
	logger    *slog.Logger
	localRoot *os.Root
	cacheRoot *os.Root
	client    *http.Client

	mu        sync.RWMutex
	mem       map[string]cachedBlob
	memOrder  []string
	memBytes  int
	misses    map[string]time.Time
	knownDisk map[string]string // id -> filename inside cacheRoot
}

// New initializes an Artwork Resolver. Invalid or missing directories degrade cleanly with warnings.
func New(cfg config.ArtworkConfig, cacheDir string, logger *slog.Logger) (*Resolver, error) {
	if cfg.MaxDownloadBytes <= 0 {
		cfg.MaxDownloadBytes = 4 << 20
	}
	if cfg.MaxDimension <= 0 {
		cfg.MaxDimension = 4096
	}
	if cfg.ThumbMaxEdge <= 0 {
		cfg.ThumbMaxEdge = 240
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	r := &Resolver{
		cfg:       cfg,
		logger:    logger,
		mem:       make(map[string]cachedBlob),
		misses:    make(map[string]time.Time),
		knownDisk: make(map[string]string),
		client: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				DisableKeepAlives: true,
			},
		},
	}

	if cfg.LocalDir != "" {
		lr, err := os.OpenRoot(cfg.LocalDir)
		if err != nil {
			logger.Warn("artwork local_dir unavailable, skipping local boxart", "dir", cfg.LocalDir, "err", err)
		} else {
			r.localRoot = lr
		}
	}

	if cacheDir != "" {
		if err := os.MkdirAll(cacheDir, 0o750); err != nil {
			logger.Warn("artwork cache_dir unavailable, falling back to in-memory cache", "dir", cacheDir, "err", err)
		} else if cr, err := os.OpenRoot(cacheDir); err != nil {
			logger.Warn("open artwork cache_dir root failed, falling back to in-memory cache", "dir", cacheDir, "err", err)
		} else {
			r.cacheRoot = cr
		}
	}

	return r, nil
}

// Close releases underlying os.Root file descriptors.
func (r *Resolver) Close() error {
	if r == nil {
		return nil
	}
	var firstErr error
	if r.localRoot != nil {
		if err := r.localRoot.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if r.cacheRoot != nil {
		if err := r.cacheRoot.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// IDFor returns the deterministic 16-character lowercase hex artwork ID for a system and title.
func IDFor(system, name string) string {
	clean := gamematch.CleanTitle(name)
	if clean == "" {
		return ""
	}
	sys := strings.ToLower(strings.TrimSpace(system))
	sum := sha256.Sum256([]byte(sys + "|" + clean))
	return hex.EncodeToString(sum[:8])
}

// ValidID reports whether id is a strictly valid 16-character lowercase hex artwork identifier.
func ValidID(id string) bool {
	return hex16Re.MatchString(id)
}

// HasCached checks whether an artwork thumbnail for (system, name) already exists in memory or disk cache.
func (r *Resolver) HasCached(system, name string) (string, bool) {
	if r == nil {
		return "", false
	}
	id := IDFor(system, name)
	if id == "" {
		return "", false
	}
	if _, _, ok := r.getCachedOnly(id); ok {
		return id, true
	}
	return id, false
}

// ResolveID finds or generates a cached thumbnail ID for a game key from memory, disk cache, or local_dir.
func (r *Resolver) ResolveID(ctx context.Context, k Key) string {
	if r == nil {
		return ""
	}
	id := IDFor(k.System, k.Name)
	if id == "" {
		return ""
	}

	if _, _, ok := r.getCachedOnly(id); ok {
		return id
	}

	if r.localRoot == nil {
		return ""
	}

	// Check negative miss cache to avoid hammering filesystem on repeated /api/v1/games requests.
	r.mu.RLock()
	missUntil, missed := r.misses[id]
	r.mu.RUnlock()
	if missed && time.Now().Before(missUntil) {
		return ""
	}

	blob, ok := r.loadFromLocalDir(k)
	if !ok {
		r.recordMiss(id)
		return ""
	}
	if err := r.storeBlob(id, blob); err != nil {
		r.logger.Warn("cache local artwork failed", "id", id, "err", err)
	}
	return id
}

// RegisterGeneratedPNG encodes and caches a generated Go image in memory (used by demo mode).
func (r *Resolver) RegisterGeneratedPNG(system, name string, img image.Image) (string, error) {
	if r == nil {
		return "", errors.New("nil artwork resolver")
	}
	id := IDFor(system, name)
	if id == "" {
		return "", errors.New("empty artwork title")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	blob, err := r.processImageBytes(buf.Bytes())
	if err != nil {
		return "", err
	}
	if err := r.storeBlob(id, blob); err != nil {
		return "", err
	}
	return id, nil
}

// CacheRemote downloads, validates, downscales, and caches an image from RetroAchievements media host.
func (r *Resolver) CacheRemote(ctx context.Context, system, name, relImagePath, mediaBaseURL string) (string, error) {
	if r == nil {
		return "", errors.New("nil artwork resolver")
	}
	id := IDFor(system, name)
	if id == "" {
		return "", errors.New("empty artwork title")
	}
	if _, _, ok := r.getCachedOnly(id); ok {
		return id, nil
	}

	cleanRel, err := validateRemoteMediaPath(relImagePath)
	if err != nil {
		return "", err
	}
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(mediaBaseURL), "/"))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		return "", fmt.Errorf("invalid media_base_url %q", mediaBaseURL)
	}

	target := &url.URL{
		Scheme: base.Scheme,
		Host:   base.Host,
		Path:   strings.TrimRight(base.Path, "/") + cleanRel,
	}

	// Copy client with strict same-origin redirect policy to block SSRF pivots.
	cli := *r.client
	cli.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 2 {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != base.Scheme || !strings.EqualFold(req.URL.Host, base.Host) {
			return errors.New("blocked cross-origin artwork redirect")
		}
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "muos-observer/1.2 (+https://github.com/websanya/muos-observer)")

	resp, err := cli.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch artwork %s: %w", cleanRel, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch artwork %s: http %d", cleanRel, resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, r.cfg.MaxDownloadBytes+1))
	if err != nil {
		return "", fmt.Errorf("read artwork %s: %w", cleanRel, err)
	}
	if int64(len(raw)) > r.cfg.MaxDownloadBytes {
		return "", fmt.Errorf("artwork %s exceeds max_download_bytes (%d)", cleanRel, r.cfg.MaxDownloadBytes)
	}

	blob, err := r.processImageBytes(raw)
	if err != nil {
		return "", fmt.Errorf("decode artwork %s: %w", cleanRel, err)
	}
	if err := r.storeBlob(id, blob); err != nil {
		return "", err
	}
	return id, nil
}

// Get retrieves cached thumbnail bytes and content type strictly by 16-char lowercase hex ID.
func (r *Resolver) Get(_ context.Context, id string) ([]byte, string, bool) {
	if r == nil || !ValidID(id) {
		return nil, "", false
	}
	return r.getCachedOnly(id)
}

// DataURI returns a safe data:image/...;base64,... string for inline SVG embedding.
func (r *Resolver) DataURI(ctx context.Context, id string) (string, bool) {
	raw, ct, ok := r.Get(ctx, id)
	if !ok || len(raw) == 0 {
		return "", false
	}
	if ct != "image/jpeg" && ct != "image/png" {
		return "", false
	}
	return "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(raw), true
}

func (r *Resolver) getCachedOnly(id string) ([]byte, string, bool) {
	r.mu.RLock()
	if b, ok := r.mem[id]; ok {
		r.mu.RUnlock()
		return b.data, b.contentType, true
	}
	r.mu.RUnlock()

	if r.cacheRoot == nil {
		return nil, "", false
	}

	for _, cand := range []struct {
		ext string
		ct  string
	}{
		{".jpg", "image/jpeg"},
		{".png", "image/png"},
	} {
		name := id + cand.ext
		f, err := r.cacheRoot.Open(name)
		if err != nil {
			continue
		}
		raw, rerr := io.ReadAll(io.LimitReader(f, r.cfg.MaxDownloadBytes))
		_ = f.Close()
		if rerr != nil || len(raw) == 0 {
			continue
		}
		b := cachedBlob{data: raw, contentType: cand.ct}
		r.putMemory(id, b)
		return b.data, b.contentType, true
	}
	return nil, "", false
}

func (r *Resolver) storeBlob(id string, b cachedBlob) error {
	r.putMemory(id, b)
	r.mu.Lock()
	delete(r.misses, id)
	r.mu.Unlock()

	if r.cacheRoot == nil {
		return nil
	}
	ext := ".jpg"
	if b.contentType == "image/png" {
		ext = ".png"
	}
	finalName := id + ext
	tmpName := id + ext + ".tmp"

	f, err := r.cacheRoot.OpenFile(tmpName, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b.data); err != nil {
		_ = f.Close()
		_ = r.cacheRoot.Remove(tmpName)
		return err
	}
	if err := f.Close(); err != nil {
		_ = r.cacheRoot.Remove(tmpName)
		return err
	}
	if err := r.cacheRoot.Rename(tmpName, finalName); err != nil {
		_ = r.cacheRoot.Remove(tmpName)
		return err
	}
	r.mu.Lock()
	r.knownDisk[id] = finalName
	r.mu.Unlock()
	return nil
}

func (r *Resolver) putMemory(id string, b cachedBlob) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if prev, ok := r.mem[id]; ok {
		r.memBytes -= len(prev.data)
		r.mem[id] = b
		r.memBytes += len(b.data)
		return
	}
	for (len(r.mem) >= maxMemoryEntries || r.memBytes+len(b.data) > maxMemoryBytes) && len(r.memOrder) > 0 {
		oldest := r.memOrder[0]
		r.memOrder = r.memOrder[1:]
		if old, exists := r.mem[oldest]; exists {
			r.memBytes -= len(old.data)
			delete(r.mem, oldest)
		}
	}
	r.mem[id] = b
	r.memOrder = append(r.memOrder, id)
	r.memBytes += len(b.data)
}

func (r *Resolver) recordMiss(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.misses) >= maxMissCache {
		now := time.Now()
		for k, exp := range r.misses {
			if now.After(exp) {
				delete(r.misses, k)
			}
		}
		if len(r.misses) >= maxMissCache {
			r.misses = make(map[string]time.Time)
		}
	}
	r.misses[id] = time.Now().Add(missTTL)
}

func (r *Resolver) loadFromLocalDir(k Key) (cachedBlob, bool) {
	sysDirs := candidateSystems(k.System, k.GameKey)
	stems := candidateStems(k.Name, k.Path, k.GameKey)
	exts := []string{".png", ".jpg", ".jpeg"}

	for _, sys := range sysDirs {
		if !safeSegment(sys) {
			continue
		}
		for _, stem := range stems {
			if !safeSegment(stem) {
				continue
			}
			for _, sub := range []string{"box", ""} {
				for _, ext := range exts {
					rel := sys + "/" + stem + ext
					if sub != "" {
						rel = sys + "/" + sub + "/" + stem + ext
					}
					f, err := r.localRoot.Open(rel)
					if err != nil {
						continue
					}
					raw, rerr := io.ReadAll(io.LimitReader(f, r.cfg.MaxDownloadBytes+1))
					_ = f.Close()
					if rerr != nil || int64(len(raw)) > r.cfg.MaxDownloadBytes {
						continue
					}
					blob, perr := r.processImageBytes(raw)
					if perr != nil {
						continue
					}
					return blob, true
				}
			}
		}
	}
	return cachedBlob{}, false
}

func candidateSystems(system, gameKey string) []string {
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		for _, prev := range out {
			if prev == s {
				return
			}
		}
		out = append(out, s)
	}
	add(system)
	if idx := strings.IndexByte(gameKey, '/'); idx > 0 {
		prefix := strings.TrimSpace(gameKey[:idx])
		add(prefix)
		add(strings.ToUpper(prefix))
	}
	return out
}

func candidateStems(name, romPath, gameKey string) []string {
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		for _, prev := range out {
			if prev == s {
				return
			}
		}
		out = append(out, s)
	}
	if stem := gamematch.ROMStem(romPath); stem != "" {
		add(stem)
		add(gamematch.StripTags(stem))
	}
	add(name)
	add(gamematch.StripTags(name))
	if stem := gamematch.ROMStem(gameKey); stem != "" {
		add(stem)
		add(gamematch.StripTags(stem))
	}
	return out
}

func safeSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
		return false
	}
	if strings.ContainsAny(seg, "/\\\x00") || strings.Contains(seg, "..") {
		return false
	}
	return true
}

var reRemoteMediaPath = regexp.MustCompile(`^/Images/[A-Za-z0-9_./-]+\.(png|jpe?g)$`)

func validateRemoteMediaPath(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == raMissingPlaceholder {
		return "", errors.New("missing or placeholder artwork path")
	}
	if strings.Contains(s, "://") || strings.Contains(s, "//") || strings.Contains(s, "..") || strings.ContainsAny(s, "?#@%\\\x00") {
		return "", fmt.Errorf("disallowed artwork media path %q", s)
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(s, "/"))
	if !strings.HasPrefix(cleaned, "/Images/") {
		return "", fmt.Errorf("artwork path %q must reside under /Images/", cleaned)
	}
	ext := strings.ToLower(path.Ext(cleaned))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
		return "", fmt.Errorf("unsupported artwork extension %q", ext)
	}
	if !reRemoteMediaPath.MatchString(strings.TrimSuffix(cleaned, path.Ext(cleaned)) + ext) {
		return "", fmt.Errorf("disallowed characters in artwork path %q", cleaned)
	}
	return cleaned, nil
}

func (r *Resolver) processImageBytes(raw []byte) (cachedBlob, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return cachedBlob{}, fmt.Errorf("decode image header: %w", err)
	}
	if format != "png" && format != "jpeg" {
		return cachedBlob{}, fmt.Errorf("unsupported image format %q", format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > r.cfg.MaxDimension || cfg.Height > r.cfg.MaxDimension {
		return cachedBlob{}, fmt.Errorf("image dimensions %dx%d exceed limit %d", cfg.Width, cfg.Height, r.cfg.MaxDimension)
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixelCount {
		return cachedBlob{}, fmt.Errorf("image pixel count %dx%d exceeds cap", cfg.Width, cfg.Height)
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return cachedBlob{}, fmt.Errorf("decode image: %w", err)
	}

	dst := downscaleNRGBA(src, r.cfg.ThumbMaxEdge)
	var out bytes.Buffer
	if hasTransparency(dst) {
		enc := png.Encoder{CompressionLevel: png.BestCompression}
		if err := enc.Encode(&out, dst); err != nil {
			return cachedBlob{}, err
		}
		return cachedBlob{data: out.Bytes(), contentType: "image/png"}, nil
	}
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 82}); err != nil {
		return cachedBlob{}, err
	}
	return cachedBlob{data: out.Bytes(), contentType: "image/jpeg"}, nil
}

func downscaleNRGBA(src image.Image, maxEdge int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dw, dh := sw, sh
	if maxEdge > 0 && (sw > maxEdge || sh > maxEdge) {
		if sw >= sh {
			dw = maxEdge
			dh = max(1, (sh*maxEdge+sw/2)/sw)
		} else {
			dh = maxEdge
			dw = max(1, (sw*maxEdge+sh/2)/sh)
		}
	}

	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	if dw == sw && dh == sh {
		for y := 0; y < dh; y++ {
			for x := 0; x < dw; x++ {
				dst.Set(x, y, color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)))
			}
		}
		return dst
	}

	// Area-averaging box filter for clean downscaling without aliasing.
	for dy := 0; dy < dh; dy++ {
		sy0 := float64(dy) * float64(sh) / float64(dh)
		sy1 := float64(dy+1) * float64(sh) / float64(dh)
		iy0 := int(sy0)
		iy1 := int(sy1)
		if float64(iy1) < sy1 {
			iy1++
		}
		if iy1 > sh {
			iy1 = sh
		}
		for dx := 0; dx < dw; dx++ {
			sx0 := float64(dx) * float64(sw) / float64(dw)
			sx1 := float64(dx+1) * float64(sw) / float64(dw)
			ix0 := int(sx0)
			ix1 := int(sx1)
			if float64(ix1) < sx1 {
				ix1++
			}
			if ix1 > sw {
				ix1 = sw
			}
			var rSum, gSum, bSum, aSum, count uint64
			for sy := iy0; sy < iy1; sy++ {
				for sx := ix0; sx < ix1; sx++ {
					c := color.NRGBAModel.Convert(src.At(b.Min.X+sx, b.Min.Y+sy)).(color.NRGBA)
					rSum += uint64(c.R)
					gSum += uint64(c.G)
					bSum += uint64(c.B)
					aSum += uint64(c.A)
					count++
				}
			}
			if count == 0 {
				count = 1
			}
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8(min(rSum/count, 255)),
				G: uint8(min(gSum/count, 255)),
				B: uint8(min(bSum/count, 255)),
				A: uint8(min(aSum/count, 255)),
			})
		}
	}
	return dst
}

func hasTransparency(img *image.NRGBA) bool {
	pix := img.Pix
	for i := 3; i < len(pix); i += 4 {
		if pix[i] < 250 {
			return true
		}
	}
	return false
}
