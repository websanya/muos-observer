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
		Observer:      model.ObserverInfo{OK: 1, Version: "0.1.0"},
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
