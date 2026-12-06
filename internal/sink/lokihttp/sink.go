package lokihttp

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
)

// Sink pushes structured events directly to Loki (/loki/api/v1/push) using stdlib HTTP+gzip+JSON.
type Sink struct {
	cfg    config.LokiHTTPConfig
	client *http.Client
}

func New(cfg config.LokiHTTPConfig) *Sink {
	return &Sink{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout.Duration,
		},
	}
}

func (s *Sink) Name() string { return "loki_http" }

func (s *Sink) PublishSnapshot(_ context.Context, _ model.FleetSnapshot) error { return nil }

func (s *Sink) PublishEvents(ctx context.Context, events []model.Event) error {
	if len(events) == 0 {
		return nil
	}

	type lokiStream struct {
		Stream map[string]string `json:"stream"`
		Values [][]any           `json:"values"`
	}
	type lokiPayload struct {
		Streams []lokiStream `json:"streams"`
	}

	byDevice := make(map[string]*lokiStream)
	for _, ev := range events {
		st, ok := byDevice[ev.DeviceID]
		if !ok {
			labels := make(map[string]string, len(s.cfg.StaticLabels)+1)
			for k, v := range s.cfg.StaticLabels {
				labels[k] = v
			}
			if _, hasJob := labels["job"]; !hasJob {
				labels["job"] = "muos"
			}
			labels["device"] = ev.DeviceID
			st = &lokiStream{Stream: labels}
			byDevice[ev.DeviceID] = st
		}

		line, err := json.Marshal(ev)
		if err != nil {
			return fmt.Errorf("marshal loki event: %w", err)
		}
		tsNs := strconv.FormatInt(ev.TS.UTC().UnixNano(), 10)
		if s.cfg.StructuredMetadata {
			meta := map[string]string{"event": ev.Event}
			if ev.Site != "" {
				meta["site"] = ev.Site
			}
			st.Values = append(st.Values, []any{tsNs, string(line), meta})
		} else {
			st.Values = append(st.Values, []any{tsNs, string(line)})
		}
	}

	payload := lokiPayload{Streams: make([]lokiStream, 0, len(byDevice))}
	for _, st := range byDevice {
		payload.Streams = append(payload.Streams, *st)
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal loki push payload: %w", err)
	}

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(raw); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.URL, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	if s.cfg.TenantID != "" {
		req.Header.Set("X-Scope-OrgID", s.cfg.TenantID)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("loki push request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("loki push returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func (s *Sink) Close() error { return nil }
