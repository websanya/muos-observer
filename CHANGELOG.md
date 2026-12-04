# Changelog

All notable changes to `muos-observer` are documented in this file.

## [1.0.0] - 2026-12-04

First production-verified stable release tested end-to-end on real muOS Andromeda (`2606.0_ANDROMEDA`) hardware with Zabbix 8.0, Grafana Loki 3.x + Alloy, and Grafana 13.3 (Infinity).

### Highlights
- **Dual transport modes (Pull, HTTPS Push, and Hybrid):**
  - Zero-install multi-site LAN/VPN polling of muOS Andromeda Web Dashboard (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`) with deterministic priority and `identity` enforcement.
  - Anywhere HTTPS Push (`POST /api/v1/ingest/{device_id}`) powered by a 5 KB POSIX BusyBox script (`scripts/muos-push.sh`, zero microSD writes, gzip ~1 KB/tick), constant-time SHA-256 Bearer auth, compressed/uncompressed anti-gzip-bomb limits, per-device rate limiting, sticky `site_by_gateway` tagging, and offline watchdog.
- **Durable SQLite analytics & "Gaming Wrapped":**
  - Pure-Go embedded SQLite (`CGO_ENABLED=0`) with idempotent `tracker.json` session ingestion and live-session reconciliation.
  - Built-in legacy pre-Andromeda system normalization (`FC` → `Nintendo NES - Famicom`, `GBA`, `SFC`, `MD`, etc.) plus custom case-insensitive `analytics.system_aliases`.
  - Read-only `/api/v1/{status,games,sessions,wrapped}` HTTP API and optional atomic `sinks.file_snapshot.wrapped_path` export for internal/air-gapped Grafana containers.
- **Production observability integration:**
  - Atomic multi-device `file_snapshot` (`schema_version: 1`) + ready-to-import Zabbix 7.0/8.0 active-agent template (`dashboards/zabbix-template-muos-observer.yaml`, verified 34/34 items, 0 unsupported).
  - Logrotate-safe `jsonl_events` sink (`SIGHUP` + `os.SameFile`) and direct gzip `loki_http` sink with Loki 3.x structured metadata.
  - Ready-to-import Grafana dashboard (`dashboards/grafana-muos-observer.json`) backed by automated contract tests (`dashboards/dashboards_test.go`).
  - Hardened systemd + Docker distroless (`nonroot`) deployment presets and self-hosting HTTPS Push guide (`docs/HTTPS-PUSH.md`).
