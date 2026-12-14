#!/usr/bin/env bash
# Generic remote updater for muos-observer systemd hosts.
# Zero hardcoded hostnames, IPs, or secrets; all parameters come from flags or env vars.
set -euo pipefail

umask 077

TAG="${TAG:-}"
ARCH="${ARCH:-amd64}"
REPO="${REPO:-websanya/muos-observer}"
HOST="${DEPLOY_HOST:-}"
PORT="${DEPLOY_PORT:-22}"
REMOTE_USER="${DEPLOY_USER:-}"
KEY_FILE="${DEPLOY_KEY_FILE:-}"
KNOWN_HOSTS="${DEPLOY_KNOWN_HOSTS_FILE:-}"
BINARY_PATH=""
SHA256=""
BIN="${DEPLOY_BIN_PATH:-/usr/local/bin/muos-observer}"
CONFIG="${DEPLOY_CONFIG_PATH:-/etc/muos-observer/config.yaml}"
SERVICE="${DEPLOY_SERVICE_NAME:-muos-observer}"
HEALTH_URL="${DEPLOY_HEALTH_URL:-http://127.0.0.1:8080/healthz}"
TIMEOUT="${DEPLOY_TIMEOUT:-15}"
VERIFY_ATTESTATION=0

log() { printf '[muos-observer] %s\n' "$*" >&2; }
die() { log "ERROR: $*"; exit 1; }

usage() {
  cat <<'EOF'
Usage: update-muos-observer.sh --tag vX.Y.Z --host HOST --user USER [options]

Options:
  --tag TAG            SemVer release tag (vX.Y.Z)
  --arch ARCH          amd64 or arm64 (default: amd64)
  --repo OWNER/REPO    GitHub repository (default: websanya/muos-observer)
  --host HOST          Target SSH host
  --port PORT          Target SSH port (default: 22)
  --user USER          Target SSH username
  --key-file PATH      Optional SSH private key path
  --known-hosts PATH   Optional SSH known_hosts path
  --binary PATH        Local pre-extracted binary (skips gh download)
  --sha256 HEX         Expected SHA-256 of the binary
  --attestation        Verify SLSA provenance via gh attestation verify
  --bin PATH           Target binary path (default: /usr/local/bin/muos-observer)
  --config PATH        Target config path (default: /etc/muos-observer/config.yaml)
  --service NAME       Target systemd service name (default: muos-observer)
  --health-url URL     Loopback healthz URL (default: http://127.0.0.1:8080/healthz)
  --timeout SECONDS    Health poll timeout in seconds (default: 15)
EOF
}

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
    --binary) BINARY_PATH="$2"; shift 2 ;;
    --sha256) SHA256="$2"; shift 2 ;;
    --attestation) VERIFY_ATTESTATION=1; shift ;;
    --bin) BIN="$2"; shift 2 ;;
    --config) CONFIG="$2"; shift 2 ;;
    --service) SERVICE="$2"; shift 2 ;;
    --health-url) HEALTH_URL="$2"; shift 2 ;;
    --timeout) TIMEOUT="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown option: $1" ;;
  esac
done

[[ "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "invalid --tag: $TAG (expected vX.Y.Z)"
[[ "$ARCH" == "amd64" || "$ARCH" == "arm64" ]] || die "invalid --arch: $ARCH"
[[ "$HOST" =~ ^[A-Za-z0-9][A-Za-z0-9._%:-]*$ ]] || die "invalid --host"
[[ "$REMOTE_USER" =~ ^[A-Za-z_][A-Za-z0-9._-]*$ ]] || die "invalid --user"
[[ "$PORT" =~ ^[0-9]+$ ]] && [ "$PORT" -ge 1 ] && [ "$PORT" -le 65535 ] || die "invalid --port"
[[ "$SERVICE" =~ ^[A-Za-z0-9@._-]+$ ]] || die "invalid --service"
[[ "$TIMEOUT" =~ ^[0-9]+$ ]] && [ "$TIMEOUT" -ge 1 ] && [ "$TIMEOUT" -le 120 ] || die "invalid --timeout"
[[ "$BIN" == /* ]] || die "--bin must be an absolute path"
[[ "$CONFIG" == /* ]] || die "--config must be an absolute path"

WORKDIR="$(mktemp -d)"
cleanup_local() { rm -rf "$WORKDIR"; }
trap cleanup_local EXIT

if [ -n "$BINARY_PATH" ]; then
  [ -f "$BINARY_PATH" ] || die "binary not found: $BINARY_PATH"
  FINAL_BIN="$BINARY_PATH"
else
  command -v gh >/dev/null 2>&1 || die "gh CLI is required when --binary is not provided"
  TARBALL_NAME="muos-observer-linux-${ARCH}.tar.gz"
  gh release download "$TAG" \
    --repo "$REPO" \
    --pattern "$TARBALL_NAME" \
    --pattern "SHA256SUMS.txt" \
    --dir "$WORKDIR"
  EXPECTED_TAR_SHA="$(awk -v f="$TARBALL_NAME" '$2 == f || $2 == "*"f {print $1}' "$WORKDIR/SHA256SUMS.txt")"
  [ -n "$EXPECTED_TAR_SHA" ] && [ "$(printf '%s\n' "$EXPECTED_TAR_SHA" | wc -l)" -eq 1 ] \
    || die "exact checksum entry not found for $TARBALL_NAME"
  ACTUAL_TAR_SHA="$(sha256sum "$WORKDIR/$TARBALL_NAME" | awk '{print $1}')"
  [ "$ACTUAL_TAR_SHA" = "$EXPECTED_TAR_SHA" ] || die "tarball sha256 mismatch"
  if [ "$VERIFY_ATTESTATION" -eq 1 ]; then
    gh attestation verify "$WORKDIR/$TARBALL_NAME" \
      --repo "$REPO" \
      --signer-workflow "${REPO}/.github/workflows/ci.yml"
  fi
  tar -xzf "$WORKDIR/$TARBALL_NAME" -C "$WORKDIR"
  MATCHES="$(find "$WORKDIR" -type f -name muos-observer)"
  [ "$(printf '%s\n' "$MATCHES" | sed '/^$/d' | wc -l)" -eq 1 ] \
    || die "expected exactly 1 muos-observer binary inside $TARBALL_NAME"
  FINAL_BIN="$(printf '%s\n' "$MATCHES" | head -n 1)"
fi

ACTUAL_SHA256="$(sha256sum "$FINAL_BIN" | awk '{print $1}')"
if [ -n "$SHA256" ]; then
  [ "$ACTUAL_SHA256" = "$SHA256" ] || die "binary sha256 mismatch"
fi
log "verified binary sha256: $ACTUAL_SHA256"

STAGE_ID="$(printf '%s' "$ACTUAL_SHA256" | cut -c1-12)-$$"
REMOTE_STAGE=".muos-observer-${TAG}-${STAGE_ID}.new"
TARGET="${REMOTE_USER}@${HOST}"
if [[ "$HOST" == *:* ]]; then
  SCP_TARGET="${REMOTE_USER}@[${HOST}]"
else
  SCP_TARGET="$TARGET"
fi

SSH_OPTS=(
  -o BatchMode=yes
  -o StrictHostKeyChecking=yes
  -o IdentitiesOnly=yes
  -o LogLevel=ERROR
  -p "$PORT"
)
SCP_OPTS=(
  -P "$PORT"
  -o BatchMode=yes
  -o StrictHostKeyChecking=yes
  -o IdentitiesOnly=yes
  -o LogLevel=ERROR
)
if [ -n "$KEY_FILE" ]; then
  SSH_OPTS+=(-i "$KEY_FILE")
  SCP_OPTS+=(-i "$KEY_FILE")
fi
if [ -n "$KNOWN_HOSTS" ]; then
  SSH_OPTS+=(-o "UserKnownHostsFile=$KNOWN_HOSTS")
  SCP_OPTS+=(-o "UserKnownHostsFile=$KNOWN_HOSTS")
fi

quote_arg() { printf '%q ' "$1"; }
REMOTE_ARGS="$(quote_arg "$BIN")$(quote_arg "$CONFIG")$(quote_arg "$SERVICE")$(quote_arg "$HEALTH_URL")$(quote_arg "$REMOTE_STAGE")$(quote_arg "$TIMEOUT")$(quote_arg "$ACTUAL_SHA256")$(quote_arg "$TAG")"

log "uploading staged binary for $TAG ($ARCH)"
scp "${SCP_OPTS[@]}" -- "$FINAL_BIN" "${SCP_TARGET}:${REMOTE_STAGE}"

log "installing and verifying on target host"
ssh "${SSH_OPTS[@]}" -- "$TARGET" "bash -s -- ${REMOTE_ARGS}" <<'REMOTE_EOF'
set -euo pipefail

main() {
  local BIN="$1"
  local CONFIG="$2"
  local SERVICE="$3"
  local HEALTH_URL="$4"
  STAGE="$5"
  local TIMEOUT="$6"
  local EXPECTED_SHA256="$7"
  local TAG="$8"

  umask 077

  log() { printf '[muos-observer:remote] %s\n' "$*" >&2; }
  die() { log "ERROR: $*"; exit 1; }

  run_priv() {
    if [ "$(id -u)" -eq 0 ]; then
      "$@" </dev/null
    else
      sudo -n "$@" </dev/null
    fi
  }

  command -v curl >/dev/null 2>&1 || die "curl is required on the target host"
  command -v sha256sum >/dev/null 2>&1 || die "sha256sum is required on the target host"
  [ -f "$STAGE" ] && [ -s "$STAGE" ] || die "staged binary missing or empty"

  local BIN_DIR
  BIN_DIR="$(dirname "$BIN")"
  ROOT_STAGE="${BIN_DIR}/.muos-observer-stage.$$"
  local BACKUP="${BIN}.bak"
  local BACKED_UP=0

  cleanup() {
    if [ -n "${STAGE:-}" ]; then rm -f "$STAGE" >/dev/null 2>&1 || true; fi
    if [ -n "${ROOT_STAGE:-}" ]; then run_priv rm -f "$ROOT_STAGE" >/dev/null 2>&1 || true; fi
  }
  trap cleanup EXIT

  # Copy into root-owned directory BEFORE verifying digest and executing validate
  # so the user-writable upload path cannot be swapped mid-flight (TOCTOU).
  run_priv cp "$STAGE" "$ROOT_STAGE"
  run_priv chmod 0755 "$ROOT_STAGE"

  local REMOTE_SHA256
  REMOTE_SHA256="$(run_priv sha256sum "$ROOT_STAGE" | awk '{print $1}')"
  if [ "$REMOTE_SHA256" != "$EXPECTED_SHA256" ]; then
    die "remote binary sha256 mismatch"
  fi
  log "remote sha256 verified"

  # Silence stdout/stderr on failure so config secrets are never printed to public CI logs.
  if ! run_priv "$ROOT_STAGE" validate -config "$CONFIG" >/dev/null 2>&1; then
    die "config preflight validation failed (inspect locally on host)"
  fi
  log "config preflight ok"

  if [ -e "$BIN" ]; then
    local BAK_TMP="${BIN_DIR}/.muos-observer-bak.$$"
    run_priv cp -p "$BIN" "$BAK_TMP"
    run_priv mv -f "$BAK_TMP" "$BACKUP"
    BACKED_UP=1
    log "backup refreshed"
  fi

  run_priv mv -f "$ROOT_STAGE" "$BIN"
  log "atomic install complete for $TAG"

  restart_service() {
    run_priv systemctl restart "$SERVICE"
  }

  health_poll() {
    local deadline=$(( $(date +%s) + TIMEOUT ))
    while :; do
      if run_priv systemctl is-active --quiet "$SERVICE"; then
        local code
        code="$(curl -sS --max-time 2 -o /dev/null -w '%{http_code}' "$HEALTH_URL" </dev/null || echo 000)"
        if [ "$code" = "200" ]; then
          return 0
        fi
      fi
      if [ "$(date +%s)" -ge "$deadline" ]; then
        return 1
      fi
      sleep 1
    done
  }

  rollback() {
    if [ "$BACKED_UP" -eq 1 ] && [ -f "$BACKUP" ]; then
      log "health check failed, rolling back to previous binary"
      local rb_tmp="${BIN_DIR}/.muos-observer-rb.$$"
      run_priv cp -p "$BACKUP" "$rb_tmp"
      run_priv chmod 0755 "$rb_tmp"
      run_priv mv -f "$rb_tmp" "$BIN"
      if restart_service && health_poll; then
        log "rollback succeeded and service is healthy"
      else
        log "CRITICAL: rollback failed to restore healthy service"
      fi
    else
      log "first-install health check failed; removing broken binary"
      run_priv rm -f "$BIN" || true
    fi
  }

  if restart_service && health_poll; then
    log "service active and healthz=200; deploy complete"
  else
    rollback
    exit 1
  fi
}

main "$@"
exit $?
REMOTE_EOF

log "deploy finished successfully"
