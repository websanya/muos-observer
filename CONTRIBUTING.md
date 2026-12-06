# Contributing to muos-observer

Bug reports, sanitized fixtures from new muOS releases or handheld models, and focused pull requests are welcome.

## Sharing fixtures from new muOS builds or handhelds

If a newer muOS build changes `/state/*.json`, collect redacted fixtures in one command:

```bash
muos-observer probe -url http://<handheld-ip> -dump-sanitized ./muos-fixtures
```

Review the generated JSON files to confirm no personal data remains, then attach them to an issue using the **Device or muOS version compatibility** template.

## Development workflow

Run checks locally with Go 1.26+ or Docker:

```bash
make docker-test
make docker-vuln
```

Or natively:

```bash
go vet ./...
go test -race -count=1 ./...
```

## Guidelines

- Keep `CGO_ENABLED=0` compatibility and avoid unnecessary third-party dependencies.
- Keep Prometheus labels, Loki stream labels, and Zabbix discovery keys strictly low-cardinality (never put ROM titles, hostnames, IPs, or SSIDs in labels).
- Never commit real serial numbers, MAC addresses, SSIDs, LAN IPs, domains, or tokens. Use RFC 5737 documentation IPs (`192.0.2.x`, `198.51.100.x`) and synthetic IDs in tests and fixtures.
- Update or add tests when changing parsers, state machine logic, HTTP endpoints, or dashboard contracts (`dashboards/dashboards_test.go`).
