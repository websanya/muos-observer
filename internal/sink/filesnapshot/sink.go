package filesnapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/websanya/muos-observer/internal/model"
)

// Sink atomically writes the multi-device FleetSnapshot JSON to disk for Zabbix Agent 2.
type Sink struct {
	path string
	mode os.FileMode
}

func New(path string, mode os.FileMode) (*Sink, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir snapshot dir %q: %w", dir, err)
	}
	return &Sink{path: path, mode: mode}, nil
}

func (s *Sink) Name() string { return "file_snapshot" }

func (s *Sink) PublishSnapshot(_ context.Context, snap model.FleetSnapshot) error {
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal fleet snapshot: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(s.path)
	base := filepath.Base(s.path)
	// Always create temp file in the target directory to avoid EXDEV across PrivateTmp mounts.
	tmp, err := os.CreateTemp(dir, "."+base+".tmp.*")
	if err != nil {
		return fmt.Errorf("create temp snapshot: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp snapshot: %w", err)
	}
	if err := tmp.Chmod(s.mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp snapshot: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp snapshot: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp snapshot: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("rename snapshot: %w", err)
	}
	cleanup = false
	return nil
}

func (s *Sink) PublishEvents(_ context.Context, _ []model.Event) error { return nil }
func (s *Sink) Close() error                                           { return nil }
