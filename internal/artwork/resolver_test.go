package artwork

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/websanya/muos-observer/internal/config"
)

func makeTestPNG(t *testing.T, w, h int, alpha uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 230, G: 77, B: 86, A: alpha})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestLocalCatalogueLookupAndDiskCache(t *testing.T) {
	tmp := t.TempDir()
	localDir := filepath.Join(tmp, "catalogue")
	cacheDir := filepath.Join(tmp, "cache")
	boxDir := filepath.Join(localDir, "Nintendo Game Boy Advance", "box")
	if err := os.MkdirAll(boxDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Transparent 600x400 PNG -> should downscale to 240x160 and preserve PNG alpha.
	if err := os.WriteFile(filepath.Join(boxDir, "Metroid Fusion.png"), makeTestPNG(t, 600, 400, 128), 0o644); err != nil {
		t.Fatal(err)
	}

	r, err := New(config.ArtworkConfig{
		LocalDir:         localDir,
		MaxDownloadBytes: 4 << 20,
		MaxDimension:     4096,
		ThumbMaxEdge:     240,
	}, cacheDir, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer r.Close()

	id := r.ResolveID(context.Background(), Key{
		System: "Nintendo Game Boy Advance",
		Name:   "Metroid Fusion (USA)",
		Path:   "/mnt/sdcard/ROMS/GBA/Metroid Fusion (USA).gba",
	})
	if !ValidID(id) {
		t.Fatalf("expected valid 16-hex artwork ID, got %q", id)
	}
	raw, ct, ok := r.Get(context.Background(), id)
	if !ok || ct != "image/png" || len(raw) == 0 {
		t.Fatalf("expected cached image/png, got ok=%v ct=%q len=%d", ok, ct, len(raw))
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode cached thumb: %v", err)
	}
	if cfg.Width != 240 || cfg.Height != 160 {
		t.Fatalf("expected downscaled 240x160, got %dx%d", cfg.Width, cfg.Height)
	}

	uri, ok := r.DataURI(context.Background(), id)
	if !ok || !strings.HasPrefix(uri, "data:image/png;base64,") {
		t.Fatalf("unexpected DataURI: ok=%v prefix=%q", ok, uri[:min(30, len(uri))])
	}

	// Re-open resolver without localDir to verify disk cache persistence.
	r2, err := New(config.ArtworkConfig{MaxDownloadBytes: 4 << 20, MaxDimension: 4096, ThumbMaxEdge: 240}, cacheDir, nil)
	if err != nil {
		t.Fatalf("New r2: %v", err)
	}
	defer r2.Close()
	if _, ct2, ok2 := r2.Get(context.Background(), id); !ok2 || ct2 != "image/png" {
		t.Fatalf("expected disk cache hit on restart, got ok=%v ct=%q", ok2, ct2)
	}
}

func TestCacheRemoteSSRFAndOpaqueJPEG(t *testing.T) {
	pngBytes := makeTestPNG(t, 480, 480, 255)
	mediaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/Images/066027.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		case "/Images/redirect.png":
			http.Redirect(w, req, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mediaSrv.Close()

	r, err := New(config.ArtworkConfig{MaxDownloadBytes: 4 << 20, MaxDimension: 4096, ThumbMaxEdge: 240}, "", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer r.Close()

	// Valid opaque image -> re-encoded as compact JPEG.
	id, err := r.CacheRemote(context.Background(), "Nintendo SNES - SFC", "Chrono Trigger", "/Images/066027.png", mediaSrv.URL)
	if err != nil {
		t.Fatalf("CacheRemote valid: %v", err)
	}
	raw, ct, ok := r.Get(context.Background(), id)
	if !ok || ct != "image/jpeg" || len(raw) == 0 {
		t.Fatalf("expected image/jpeg for opaque cover, got ok=%v ct=%q len=%d", ok, ct, len(raw))
	}

	// Reject placeholder, traversal, external URLs, and cross-origin redirect.
	for _, bad := range []string{
		"/Images/000001.png",
		"https://evil.example/a.png",
		"/Images/../etc/passwd.png",
		"/other/066027.png",
		"/Images/redirect.png",
	} {
		if _, err := r.CacheRemote(context.Background(), "Nintendo SNES - SFC", "Bad "+bad, bad, mediaSrv.URL); err == nil {
			t.Errorf("expected CacheRemote(%q) to fail", bad)
		}
	}

	// Reject non-hex16 IDs on Get.
	for _, badID := range []string{"../etc/passwd", "ABCDEF0123456789", "short", "0123456789abcdef0"} {
		if _, _, ok := r.Get(context.Background(), badID); ok {
			t.Errorf("expected Get(%q) to return false", badID)
		}
	}
}

func TestImageDimensionBombRejected(t *testing.T) {
	r, err := New(config.ArtworkConfig{MaxDownloadBytes: 4 << 20, MaxDimension: 64, ThumbMaxEdge: 32}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if _, err := r.processImageBytes(makeTestPNG(t, 128, 64, 255)); err == nil {
		t.Fatal("expected image exceeding MaxDimension=64 to be rejected")
	}
}
