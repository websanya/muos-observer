package main

import (
	"archive/zip"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackMuxzipTargetFlags(t *testing.T) {
	if err := cmdPackMuxzip([]string{"-target", "unknown"}); err == nil || !strings.Contains(err.Error(), "invalid -target") {
		t.Fatal("unknown target accepted")
	}
	if err := cmdPackMuxzip([]string{"-target", "supernova", "-prefix", "init"}); err == nil || !strings.Contains(err.Error(), "-prefix") {
		t.Fatalf("conflicting prefix accepted: %v", err)
	}
}

func TestPackMuxzipLayouts(t *testing.T) {
	for _, tc := range []struct{ target, prefix string }{{"andromeda", "init"}, {"supernova", "hook/startup"}} {
		t.Run(tc.target, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "test.muxzip")
			if err := cmdPackMuxzip([]string{"-target", tc.target, "-url", "https://example.com/ingest", "-token", strings.Repeat("a", 64), "-out", out}); err != nil {
				t.Fatal(err)
			}
			z, err := zip.OpenReader(out)
			if err != nil {
				t.Fatal(err)
			}
			defer z.Close()
			seen := map[string]bool{}
			for _, f := range z.File {
				seen[f.Name] = true
			}
			if len(seen) != 2 || !seen[tc.prefix+"/muos-observer-push.sh"] || !seen[tc.prefix+"/muos-observer.env"] {
				t.Fatalf("unexpected entries: %v", seen)
			}
		})
	}
}
