# Engineering & QA Rules (`muos-observer`)

## Core Testing Rule (No Test, No Merge)

1. **Bug fixes:** Every bug fix must ship with a regression test that fails before the fix and passes after.
2. **New features:** Every feature must ship with deterministic tests: Go `-race` unit/contract tests, recorded fixture replay tests for Battery Lab / telemetry parsers, and BusyBox `sh -n` / `shellcheck -s sh` checks for `scripts/muos-push.sh`.
3. **Hardware-only checks:** When a behavior requires a real handheld (sleep/resume, Wi-Fi roaming, real `/sys/class/power_supply` quirks), document the verification step in the PR and run a live hardware smoke test before tagging a minor release.

## Security & Deployment Hygiene

- Never commit private hostnames, LAN IPs, tokens, SSH keys, or personal stand configs.
- Production deploys run only via the two-stage manual gated `.github/workflows/deploy.yml` (`environment: production` locked to `main`) or `presets/systemd-updater/update-muos-observer.sh` with SHA-256 and SLSA attestation verification.
- Never fake upstream OS telemetry (such as emulator exit codes); keep raw metrics honest and fix upstream bugs upstream.
