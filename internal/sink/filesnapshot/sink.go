package filesnapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/websanya/muos-observer/internal/model"
)

// WrappedProvider produces the Gaming Wrapped summary from persistent storage.
type WrappedProvider interface {
	Wrapped(ctx context.Context, deviceID string) (*model.WrappedSummary, error)
}

// Sink atomically writes the multi-device FleetSnapshot JSON (and optionally a static Wrapped JSON)
// to disk for Zabbix Agent 2 and air-gapped / internal-network Grafana Infinity proxies.
type Sink struct {
	path            string
	mode            os.FileMode
	wrappedPath     string
	wrappedProvider WrappedProvider
}

func New(path string, mode os.FileMode) (*Sink, error) {
	dir := filepath.Dir(path)
	// #nosec G301 -- Zabbix agent and proxy containers run under distinct UIDs and require directory traverse
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir snapshot dir %q: %w", dir, err)
	}
	return &Sink{path: path, mode: mode}, nil
}

// SetWrappedExport enables atomic export of the Wrapped summary JSON alongside the fleet snapshot.
func (s *Sink) SetWrappedExport(wrappedPath string, provider WrappedProvider) error {
	if wrappedPath == "" || provider == nil {
		return nil
	}
	dir := filepath.Dir(wrappedPath)
	// #nosec G301 -- Zabbix agent and proxy containers run under distinct UIDs and require directory traverse
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir wrapped snapshot dir %q: %w", dir, err)
	}
	s.wrappedPath = wrappedPath
	s.wrappedProvider = provider
	return nil
}

func (s *Sink) Name() string { return "file_snapshot" }

func (s *Sink) PublishSnapshot(ctx context.Context, snap model.FleetSnapshot) error {
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal fleet snapshot: %w", err)
	}
	data = append(data, '\n')
	if err := writeAtomic(s.path, data, s.mode); err != nil {
		return err
	}
	if s.wrappedPath != "" && s.wrappedProvider != nil {
		summary, err := s.wrappedProvider.Wrapped(ctx, "")
		if err != nil {
			return fmt.Errorf("build wrapped snapshot: %w", err)
		}
		wdata, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal wrapped snapshot: %w", err)
		}
		wdata = append(wdata, '\n')
		if err := writeAtomic(s.wrappedPath, wdata, s.mode); err != nil {
			return err
		}
	}
	return nil
}

func writeAtomic(target string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(target)
	base := filepath.Base(target)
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
	if err := tmp.Chmod(mode); err != nil {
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
	if err := os.Rename(tmpPath, target); err != nil {
		return fmt.Errorf("rename snapshot: %w", err)
	}
	cleanup = false
	return nil
}

func (s *Sink) PublishEvents(_ context.Context, _ []model.Event) error { return nil }
func (s *Sink) Close() error                                           { return nil }
