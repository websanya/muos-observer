#!/usr/bin/env bash
#
# update-muos-observer.sh
#
# Generic remote updater for muos-observer on a systemd based host.
# Fully target agnostic: every target specific value (host, port, user,
# SSH key, known hosts, install paths, service name, health URL) comes
# from CLI flags or environment variables. Nothing target specific is
# hardcoded in this script.
#
# Pipeline:
#   1. Fetch the release tarball from a GitHub Release (or use a local
#      pre-extracted binary via --binary).
#   2. Verify SHA-256 checksums (sha256sum) and, optionally, the SLSA
#      provenance attestation (gh attestation verify, via --attestation).
#   3. Copy the binary to a remote staging path.
#   4. Remote install: config validate preflight, backup of the current
#      binary, atomic swap via rename, systemd restart, healthz polling,
#      and automatic rollback to the backup on health failure.
#
set -euo pipefail

log() { printf '[muos-observer] %s\n' "$*" >&2; }
die() { log "error: $*"; exit 1; }

usage() {
  cat <<'USAGE'
Usage: update-muos-observer.sh [options]

Options:
  --tag vX.Y.Z          Release tag to deploy (required, must match ^v[0-9]+\.[0-9]+\.[0-9]+$)
  --arch amd64|arm64    Target architecture (required)
  --repo OWNER/NAME     GitHub repository (default: $GITHUB_REPOSITORY)
  --host HOSTNAME       Remote host (default: $DEPLOY_HOST)
  --port PORT           SSH port (default: 22, or $DEPLOY_PORT)
  --user USER           SSH user (default: $DEPLOY_USER)
  --key-file PATH       SSH private key file (default: $DEPLOY_SSH_KEY_FILE)
  --known-hosts PATH    known_hosts file (optional; strict host key checking always on)
  --binary PATH         Use an already extracted local binary instead of downloading
  --sha256 HEX          Expected SHA-256 of the binary being installed (verified before copy)
  --attestation         Also verify SLSA provenance via gh attestation verify (download mode)
  --bin PATH            Install path (default: /usr/local/bin/muos-observer)
  --config PATH         Config path (default: /etc/muos-observer/config.yaml)
  --service NAME        systemd service name (default: muos-observer)
  --health-url URL      Health endpoint (default: http://127.0.0.1:8080/healthz)
  --timeout SECONDS     Health polling timeout (default: 15)

Every flag falls back to the matching DEPLOY_* environment variable, so CI
systems can drive this script without passing every flag explicitly.
USAGE
}

TAG="${TAG:-}"
ARCH="${ARCH:-}"
REPO="${REPO:-${GITHUB_REPOSITORY:-}}"
HOST="${DEPLOY_HOST:-}"
PORT="${DEPLOY_PORT:-22}"
REMOTE_USER="${DEPLOY_USER:-}"
KEY_FILE="${DEPLOY_SSH_KEY_FILE:-}"
KNOWN_HOSTS="${DEPLOY_KNOWN_HOSTS_FILE:-}"
BIN="${DEPLOY_BIN_PATH:-/usr/local/bin/muos-observer}"
CONFIG="${DEPLOY_CONFIG_PATH:-/etc/muos-observer/config.yaml}"
SERVICE="${DEPLOY_SERVICE_NAME:-muos-observer}"
HEALTH_URL="${DEPLOY_HEALTH_URL:-http://127.0.0.1:8080/healthz}"
TIMEOUT=15
BINARY=""
SHA256=""
ATTESTATION=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --tag) TAG="$2"; shift 2 ;;
    --arch) ARCH="$2"; shift 2 ;;
    --repo) REPO="$2"; shift 2 ;;
    --host) HOST="$2"; shift 2 ;;
    --port) PORT="$2"; shift 2 ;;
    --user) REMOTE_USER="$2"; shift 2 ;;
    --key-file) KEY_FILE="$2"; shift 2 ;;
    --known-hosts) KNOWN_HOSTS="$2"; shift 2 ;;
    --binary) BINARY="$2"; shift 2 ;;
    --sha256) SHA256="$2"; shift 2 ;;
    --attestation) ATTESTATION=1; shift ;;
    --bin) BIN="$2"; shift 2 ;;
    --config) CONFIG="$2"; shift 2 ;;
    --service) SERVICE="$2"; shift 2 ;;
    --health-url) HEALTH_URL="$2"; shift 2 ;;
    --timeout) TIMEOUT="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; die "unknown argument: $1" ;;
  esac
done

[ -n "$TAG" ] || die "--tag is required (example: v1.3.1)"
printf '%s' "$TAG" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || die "tag must match ^v[0-9]+\.[0-9]+\.[0-9]+$ (got: $TAG)"
[ -n "$ARCH" ] || die "--arch is required (amd64 or arm64)"
case "$ARCH" in
  amd64|arm64) ;;
  *) die "--arch must be amd64 or arm64 (got: $ARCH)" ;;
esac
[ -n "$HOST" ] || die "--host is required"
[ -n "$REMOTE_USER" ] || die "--user is required"
[ -n "$REPO" ] || die "--repo is required (or set GITHUB_REPOSITORY)"
case "$TIMEOUT" in
  ''|*[!0-9]*) die "--timeout must be a non-negative integer" ;;
esac
command -v sha256sum >/dev/null 2>&1 || die "sha256sum is required"

WORKDIR="$(mktemp -d)"
trap 'rm -rf "$WORKDIR"' EXIT

TARBALL_NAME="muos-observer-linux-${ARCH}.tar.gz"

if [ -n "$BINARY" ]; then
  [ -f "$BINARY" ] || die "binary not found: $BINARY"
  cp "$BINARY" "$WORKDIR/muos-observer"
  chmod 0755 "$WORKDIR/muos-observer"
  FINAL_BIN="$WORKDIR/muos-observer"
  log "using local pre-extracted binary: $BINARY"
  if [ "$ATTESTATION" -eq 1 ]; then
    log "attestation verify skipped: no release tarball in --binary mode"
  fi
else
  command -v gh >/dev/null 2>&1 || die "gh CLI is required to download the release"
  gh release download "$TAG" \
    --repo "$REPO" \
    --pattern "$TARBALL_NAME" \
    --pattern "SHA256SUMS.txt" \
    --dir "$WORKDIR"
  ( cd "$WORKDIR" && sha256sum --ignore-missing -c SHA256SUMS.txt )
  if [ "$ATTESTATION" -eq 1 ]; then
    gh attestation verify "$WORKDIR/$TARBALL_NAME" --repo "$REPO"
  fi
  tar -xzf "$WORKDIR/$TARBALL_NAME" -C "$WORKDIR"
  FINAL_BIN="$(find "$WORKDIR" -type f -name muos-observer | awk 'NR==1')"
  [ -n "$FINAL_BIN" ] || die "muos-observer binary not found inside $TARBALL_NAME"
fi

ACTUAL_SHA256="$(sha256sum "$FINAL_BIN" | awk '{print $1}')"
if [ -n "$SHA256" ]; then
  [ "$ACTUAL_SHA256" = "$SHA256" ] || die "sha256 mismatch: expected $SHA256, got $ACTUAL_SHA256"
  log "sha256 verified: $ACTUAL_SHA256"
else
  log "sha256 of installed binary: $ACTUAL_SHA256"
fi

REMOTE_STAGE=".muos-observer-${TAG}.new"
TARGET="${REMOTE_USER}@${HOST}"

SSH_OPTS=(
  -o BatchMode=yes
  -o StrictHostKeyChecking=yes
  -o IdentitiesOnly=yes
  -p "$PORT"
)
if [ -n "$KEY_FILE" ]; then SSH_OPTS+=(-i "$KEY_FILE"); fi
if [ -n "$KNOWN_HOSTS" ]; then SSH_OPTS+=(-o "UserKnownHostsFile=$KNOWN_HOSTS"); fi

SCP_OPTS=(
  -P "$PORT"
  -o BatchMode=yes
  -o StrictHostKeyChecking=yes
  -o IdentitiesOnly=yes
)
if [ -n "$KEY_FILE" ]; then SCP_OPTS+=(-i "$KEY_FILE"); fi
if [ -n "$KNOWN_HOSTS" ]; then SCP_OPTS+=(-o "UserKnownHostsFile=$KNOWN_HOSTS"); fi

quote_arg() { printf '%q ' "$1"; }

REMOTE_ARGS="$(quote_arg "$BIN")$(quote_arg "$CONFIG")$(quote_arg "$SERVICE")$(quote_arg "$HEALTH_URL")$(quote_arg "$REMOTE_STAGE")$(quote_arg "$TIMEOUT")"

log "copying binary to ${TARGET}:${REMOTE_STAGE}"
scp "${SCP_OPTS[@]}" "$FINAL_BIN" "${TARGET}:${REMOTE_STAGE}"

log "running remote install on ${TARGET}"
ssh "${SSH_OPTS[@]}" "$TARGET" "bash -s -- ${REMOTE_ARGS}" <<'REMOTE_EOF'
set -eu

BIN="$1"
CONFIG="$2"
SERVICE="$3"
HEALTH_URL="$4"
STAGE="$5"
TIMEOUT="$6"

umask 077

log() { printf '[muos-observer:remote] %s\n' "$*" >&2; }
die() { log "$*"; exit 1; }

command -v curl >/dev/null 2>&1 || die "curl is required on the target host"
[ -f "$STAGE" ] || die "staging binary not found: $STAGE"
[ -s "$STAGE" ] || die "staging binary is empty: $STAGE"
chmod 0755 "$STAGE"

if [ "$(id -u)" -eq 0 ]; then
  SUDO=()
else
  SUDO=(sudo -n)
fi

case "$STAGE" in
  /*) STAGE_EXEC="$STAGE" ;;
  *) STAGE_EXEC="./$STAGE" ;;
esac

log "validate preflight: staging binary against $CONFIG"
"${SUDO[@]}" "$STAGE_EXEC" validate -config "$CONFIG"

BACKED_UP=0
if [ -e "$BIN" ]; then
  "${SUDO[@]}" cp -p "$BIN" "${BIN}.bak"
  BACKED_UP=1
  log "backup saved: ${BIN}.bak"
fi

STAGED="$(dirname "$BIN")/.muos-observer-new.$$"
"${SUDO[@]}" cp "$STAGE" "$STAGED"
"${SUDO[@]}" chmod 0755 "$STAGED"
"${SUDO[@]}" mv -f "$STAGED" "$BIN"
log "atomic install done: $BIN"

restart_service() {
  "${SUDO[@]}" systemctl restart "$SERVICE"
}

health_poll() {
  local deadline=$(( $(date +%s) + TIMEOUT ))
  while :; do
    if curl -fsS --max-time 2 -o /dev/null "$HEALTH_URL"; then
      return 0
    fi
    if [ "$(date +%s)" -ge "$deadline" ]; then
      return 1
    fi
    sleep 1
  done
}

rollback() {
  if [ "$BACKED_UP" -eq 1 ] && [ -f "${BIN}.bak" ]; then
    log "health check failed, rolling back to ${BIN}.bak"
    local tmp
    tmp="$(dirname "$BIN")/.muos-observer-rollback.$$"
    "${SUDO[@]}" cp "${BIN}.bak" "$tmp"
    "${SUDO[@]}" chmod 0755 "$tmp"
    "${SUDO[@]}" mv -f "$tmp" "$BIN"
    restart_service || log "warning: restart after rollback failed"
    log "rollback complete"
  else
    log "no backup available; previous binary kept as-is"
  fi
}

if restart_service && health_poll; then
  log "service is healthy, deploy complete"
  rm -f "$STAGE"
else
  rollback
  rm -f "$STAGE"
  exit 1
fi
REMOTE_EOF

log "deploy finished successfully"
