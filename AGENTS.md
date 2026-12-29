# Engineering & QA Rules (`muos-observer`)

## Core Testing Rule (No Test, No Merge)

1. **Bug fixes:** Every bug fix must ship with a regression test that fails before the fix and passes after.
2. **New features:** Every feature must ship with deterministic tests: Go `-race` unit/contract tests, recorded fixture replay tests for Battery Lab / telemetry parsers, and BusyBox `sh -n` / `shellcheck -s sh` checks for `scripts/muos-push.sh`.
3. **Hardware-only checks:** When a behavior requires a real handheld (sleep/resume, Wi-Fi roaming, real `/sys/class/power_supply` quirks), document the verification step in the PR and run a live hardware smoke test before tagging a minor release.

## Security & Deployment Hygiene

- Never commit private hostnames, LAN IPs, tokens, SSH keys, or personal stand configs.
- Production deploys run only via the two-stage manual gated `.github/workflows/deploy.yml` (`environment: production` locked to `main`) or `presets/systemd-updater/update-muos-observer.sh` with SHA-256 and SLSA attestation verification.
- Never fake upstream OS telemetry (such as emulator exit codes); keep raw metrics honest and fix upstream bugs upstream.

## muOS 2612 Supernova

- On Supernova, Linux uptime includes S3. Battery Lab uses the elapsed seconds from a single matching kernel wake for the sleep duration and drain rate. Keep a new trace across stale status retries and allow a dashboard poll to precede a push. The local replay in `internal/engine/wake_sleep_test.go` covers the measured 16,413 seconds of sleep in a 16,471-second gap. Version 1.5.0 applies this rule to new intervals. Existing records stay unchanged on upgrade.

- `pack-muxzip -target supernova` writes `hook/startup/`. The default `init/` remains for 2606. The 2612 legacy init handler moves the entire init directory and can replace unrelated files.
- Push reads `/run/muos/landing/state/`, falls back to the 2606 path and then HTTP. Web Dashboard must be enabled. Its read-only state is available with Authentication enabled.
- On RG40XX H build `d6fe7afd8` with two SD cards, the startup hook launched the client and the server received HTTPS telemetry. Web Dashboard refreshes on demand. Signal `/run/muos/landing/active` before sampling and skip stale status files. Verify advancing payload timestamps as well as delivery. Preserve the private configuration before reinstalling.
