package jsonl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/websanya/muos-observer/internal/model"
)

// Sink writes structured JSONL events to a logrotate-friendly file (SIGHUP + os.SameFile reopen).
type Sink struct {
	mu   sync.Mutex
	path string
	mode os.FileMode
	file *os.File
	info os.FileInfo
}

func New(path string, mode os.FileMode) (*Sink, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("mkdir jsonl dir %q: %w", dir, err)
	}
	s := &Sink{path: path, mode: mode}
	if err := s.openLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Sink) Name() string { return "jsonl_events" }

func (s *Sink) PublishSnapshot(_ context.Context, _ model.FleetSnapshot) error { return nil }

func (s *Sink) PublishEvents(_ context.Context, events []model.Event) error {
	if len(events) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureOpenLocked(); err != nil {
		return err
	}
	for _, ev := range events {
		line, err := json.Marshal(ev)
		if err != nil {
			return fmt.Errorf("marshal event %q: %w", ev.Event, err)
		}
		line = append(line, '\n')
		if _, err := s.file.Write(line); err != nil {
			return fmt.Errorf("write jsonl event: %w", err)
		}
	}
	return nil
}

// Reopen closes and reopens the underlying log file (e.g. on SIGHUP from logrotate).
func (s *Sink) Reopen() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file != nil {
		_ = s.file.Close()
		s.file = nil
		s.info = nil
	}
	return s.openLocked()
}

func (s *Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	s.info = nil
	return err
}

func (s *Sink) ensureOpenLocked() error {
	if s.file == nil || s.info == nil {
		return s.openLocked()
	}
	stat, err := os.Stat(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			_ = s.file.Close()
			s.file = nil
			s.info = nil
			return s.openLocked()
		}
		return err
	}
	if !os.SameFile(s.info, stat) {
		_ = s.file.Close()
		s.file = nil
		s.info = nil
		return s.openLocked()
	}
	return nil
}

func (s *Sink) openLocked() error {
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, s.mode)
	if err != nil {
		return fmt.Errorf("open jsonl file %q: %w", s.path, err)
	}
	_ = f.Chmod(s.mode)
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	s.file = f
	s.info = info
	return nil
}
