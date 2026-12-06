package muxzip

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildAndSecurityValidation(t *testing.T) {
	token := strings.Repeat("a", 64)

	// Reject shell injection in URL, token, and site.
	if _, err := Build(Options{IngestURL: "https://example.com/$(id)", Token: token}); err == nil {
		t.Fatal("expected rejection for shell metacharacters in URL")
	}
	if _, err := Build(Options{IngestURL: "https://example.com/api/v1/ingest/rg40xxh", Token: "short"}); err == nil {
		t.Fatal("expected rejection for short token")
	}
	if _, err := Build(Options{IngestURL: "https://example.com/api/v1/ingest/rg40xxh", Token: token, Site: "home;rm -rf /"}); err == nil {
		t.Fatal("expected rejection for shell metacharacters in site")
	}

	outPath := filepath.Join(t.TempDir(), "test.muxzip")
	err := WriteFile(outPath, Options{
		IngestURL:    "https://muos.example.com/api/v1/ingest/rg40xxh",
		Token:        token,
		Site:         "roaming",
		PushInterval: 30,
		DetailEvery:  4,
	})
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatalf("stat muxzip: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions on muxzip containing token, got %04o", info.Mode().Perm())
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read muxzip: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(zr.File))
	}

	seen := map[string]bool{}
	for _, f := range zr.File {
		seen[f.Name] = true
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open entry %s: %v", f.Name, err)
		}
		content, _ := io.ReadAll(rc)
		rc.Close()
		if bytes.Contains(content, []byte("\r\n")) {
			t.Errorf("entry %s contains CRLF line endings", f.Name)
		}
		if f.Name == "init/muos-observer-push.sh" && f.Mode().Perm() != 0o755 {
			t.Errorf("expected 0755 for push script, got %04o", f.Mode().Perm())
		}
		if f.Name == "init/muos-observer.env" {
			if f.Mode().Perm() != 0o600 {
				t.Errorf("expected 0600 for env file, got %04o", f.Mode().Perm())
			}
			if !strings.Contains(string(content), "INGEST_TOKEN='"+token+"'") {
				t.Errorf("env missing expected token")
			}
		}
	}
	if !seen["init/muos-observer-push.sh"] || !seen["init/muos-observer.env"] {
		t.Fatalf("unexpected zip entries: %+v", seen)
	}
}
