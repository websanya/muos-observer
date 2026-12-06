# Contributing to muos-observer

**English** | [Русский](CONTRIBUTING.ru.md)

Submit bug reports, sanitized fixtures from new muOS releases or handheld models, and pull requests.

## Sharing fixtures from new muOS builds or handhelds

If a newer muOS build changes `/state/*.json`, collect redacted fixtures in one command:

```bash
muos-observer probe -url http://<handheld-ip> -dump-sanitized ./muos-fixtures
```

Review the generated JSON files to confirm no personal data remains, then attach them to an issue using the **Device or muOS version compatibility** template.

## Development workflow

Run checks locally with Docker:

```bash
make docker-test
make docker-vuln
```

Run them with local Go 1.26 or newer:

```bash
go vet ./...
go test -race -count=1 ./...
```

## Guidelines

- Keep `CGO_ENABLED=0` compatibility and avoid unnecessary third-party dependencies.
- Keep Prometheus labels, Loki stream labels, and Zabbix discovery keys low-cardinality. Never put ROM titles, hostnames, IPs, or SSIDs in labels.
- Never commit real serial numbers, MAC addresses, SSIDs, LAN IPs, domains, or tokens. Use RFC 5737 documentation IPs such as `192.0.2.x` or `198.51.100.x` and synthetic IDs in tests and fixtures.
- Update or add tests when you change parsers, state machine logic, HTTP endpoints, or dashboard contracts in `dashboards/dashboards_test.go`.
