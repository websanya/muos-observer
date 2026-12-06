# Security policy

**English** | [Русский](SECURITY.ru.md)

## Supported versions

Security fixes apply to the `v1.1.x` release series on the `main` branch.

## Reporting a vulnerability

Do not open a public GitHub issue for suspected security vulnerabilities.

Report privately through [GitHub Security Advisories](https://github.com/websanya/muos-observer/security/advisories/new). Include reproduction steps, the affected version, and the impact.

## Operational security notes

- **Keep personalized `.muxzip` files private.** `muos-observer pack-muxzip` embeds your live `INGEST_TOKEN` in the archive and writes it with mode `0600`. `.gitignore` ignores `*.muxzip` and `*.env`. Never commit or share these files.
- **Limit what your reverse proxy exposes.** In HTTPS push mode, forward only `POST /api/v1/ingest/{device_id}` to the internet. Keep `/`, `/wrapped`, `/metrics`, and `/api/v1/*` on `127.0.0.1` or behind authentication.
- **Review sanitized dumps before uploading.** `muos-observer probe -dump-sanitized` redacts serial numbers, MAC addresses, hostnames, Wi-Fi SSIDs, LAN IPs, and ROM titles and paths, though newer muOS builds may add new fields. Inspect the output JSON files before you attach them to public issues.
