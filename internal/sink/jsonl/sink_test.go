package jsonl

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/model"
)

func TestLogrotateAutoReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "events.jsonl")

	sink, err := New(path, 0o640)
	if err != nil {
		t.Fatalf("new jsonl sink: %v", err)
	}
	defer sink.Close()

	ev1 := model.Event{TS: time.Now().UTC(), Event: "device_online", DeviceID: "rg40xxh"}
	if err := sink.PublishEvents(context.Background(), []model.Event{ev1}); err != nil {
		t.Fatalf("publish ev1: %v", err)
	}

	// Simulate logrotate create: rename old file and write new event without explicit SIGHUP.
	rotated := filepath.Join(dir, "events.jsonl.1")
	if err := os.Rename(path, rotated); err != nil {
		t.Fatalf("rename: %v", err)
	}

	ev2 := model.Event{TS: time.Now().UTC(), Event: "game_started", DeviceID: "rg40xxh"}
	if err := sink.PublishEvents(context.Background(), []model.Event{ev2}); err != nil {
		t.Fatalf("publish ev2 after rotate: %v", err)
	}

	oldRaw, err := os.ReadFile(rotated)
	if err != nil {
		t.Fatalf("read rotated: %v", err)
	}
	newRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read new: %v", err)
	}
	if !strings.Contains(string(oldRaw), "device_online") {
		t.Fatalf("expected ev1 in rotated file, got %q", string(oldRaw))
	}
	if !strings.Contains(string(newRaw), "game_started") {
		t.Fatalf("expected ev2 in newly created file, got %q", string(newRaw))
	}
}
