## Summary

Describe what this pull request changes and link any related issue.

## Testing

List the checks you ran locally and any handheld model or muOS build you tested.

## Checklist

- [ ] The binary builds with `CGO_ENABLED=0`, and `go.mod` contains no unnecessary dependencies.
- [ ] Both `go vet ./...` and `go test -race -count=1 ./...` pass.
- [ ] Tests cover new behavior, and `dashboards/dashboards_test.go` passes after any change to `model.FleetSnapshot`, `/metrics`, Zabbix templates, or Grafana dashboards.
- [ ] Prometheus labels, Loki stream labels, and Zabbix discovery keys have low cardinality and exclude ROM titles, hostnames, IPs, and SSIDs.
- [ ] No real serial numbers, MAC addresses, SSIDs, LAN IPs, private domains, Bearer tokens, `.env` files, or `.muxzip` files appear in the diff, and fixtures use synthetic IDs with RFC 5737 IPs.
