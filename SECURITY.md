# Security policy

**English** | [Русский](SECURITY.ru.md)

## Supported versions

Security fixes apply to the `v1.2.x` release series on the `main` branch.

## Reporting a vulnerability

Do not open a public GitHub issue for suspected security vulnerabilities.

Report privately through [GitHub Security Advisories](https://github.com/websanya/muos-observer/security/advisories/new). Include reproduction steps, the affected version, and the impact.

## Operational security notes

- `muos-observer pack-muxzip` embeds your live `INGEST_TOKEN` in the `.muxzip` archive and writes the file with mode `0600`. `.gitignore` ignores `*.muxzip` and `*.env`; never commit or share these files.
- In HTTPS push mode, forward only `POST /api/v1/ingest/{device_id}` to the internet through your reverse proxy. Keep `/`, `/wrapped`, `/metrics`, and `/api/v1/*` on `127.0.0.1` or behind authentication.
- `muos-observer probe -dump-sanitized` redacts serial numbers, MAC addresses, hostnames, Wi-Fi SSIDs, LAN IPs, and ROM titles and paths, though newer muOS builds may add new fields. Inspect the output JSON files before attaching them to public issues.
