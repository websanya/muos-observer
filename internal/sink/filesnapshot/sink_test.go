package filesnapshot

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/websanya/muos-observer/internal/model"
)

func TestAtomicWriteAndPermissions(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "muos.json")

	sink, err := New(target, 0o644)
	if err != nil {
		t.Fatalf("new sink: %v", err)
	}
	snap := model.FleetSnapshot{
		SchemaVersion: 1,
		At:            1796376080,
		Observer:      model.ObserverInfo{OK: 1, Version: "0.3.1"},
		LLDDevices:    []model.LLDDevice{{ID: "rg40xxh", Name: "RG40XX H", Model: "rg40xx-h"}},
		Devices:       map[string]model.DeviceSnapshot{"rg40xxh": {ID: "rg40xxh", Online: 1, Valid: 1}},
	}
	if err := sink.PublishSnapshot(context.Background(), snap); err != nil {
		t.Fatalf("publish snapshot: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat snapshot: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Fatalf("expected mode 0644, got %04o", perm)
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	var decoded model.FleetSnapshot
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if decoded.Observer.OK != 1 || len(decoded.LLDDevices) != 1 {
		t.Fatalf("unexpected decoded snapshot: %+v", decoded)
	}
}

type stubWrapped struct {
	summary *model.WrappedSummary
}

func (s stubWrapped) Wrapped(_ context.Context, _ string) (*model.WrappedSummary, error) {
	return s.summary, nil
}

func TestPublishSnapshotAndWrappedExport(t *testing.T) {
	dir := t.TempDir()
	snapPath := filepath.Join(dir, "muos.json")
	wrappedPath := filepath.Join(dir, "wrapped.json")

	sink, err := New(snapPath, 0o644)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := sink.SetWrappedExport(wrappedPath, stubWrapped{
		summary: &model.WrappedSummary{
			GeneratedAt:    1796376080,
			TotalTitles:    42,
			TotalLaunches:  100,
			TotalPlaytimeS: 36000,
			SessionCount:   12,
		},
	}); err != nil {
		t.Fatalf("SetWrappedExport: %v", err)
	}

	err = sink.PublishSnapshot(context.Background(), model.FleetSnapshot{
		SchemaVersion: 1,
		At:            1796376080,
		Observer:      model.ObserverInfo{OK: 1, Version: "0.3.1"},
		Devices:       map[string]model.DeviceSnapshot{},
	})
	if err != nil {
		t.Fatalf("PublishSnapshot: %v", err)
	}

	info, err := os.Stat(wrappedPath)
	if err != nil {
		t.Fatalf("stat wrapped.json: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Fatalf("expected wrapped.json mode 0644, got %04o", perm)
	}

	rawWrapped, err := os.ReadFile(wrappedPath)
	if err != nil {
		t.Fatalf("read wrapped.json: %v", err)
	}
	var gotWrapped model.WrappedSummary
	if err := json.Unmarshal(rawWrapped, &gotWrapped); err != nil {
		t.Fatalf("unmarshal wrapped.json: %v", err)
	}
	if gotWrapped.TotalTitles != 42 || gotWrapped.SessionCount != 12 {
		t.Fatalf("unexpected wrapped.json: %+v", gotWrapped)
	}
}
