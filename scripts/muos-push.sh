#!/bin/sh
# muos-observer push daemon for muOS Andromeda (BusyBox / POSIX sh)
#
# Install on handheld:
#   Option A (recommended, no SSH): build a .muxzip with `muos-observer pack-muxzip`,
#     copy it to /ARCHIVE on your SD card, and install via Applications -> Archive Manager.
#   Option B (manual SSH):
#     1. Copy this file to /run/muos/storage/init/muos-observer-push.sh (chmod +x)
#     2. Copy scripts/muos-observer.env.example to /run/muos/storage/init/muos-observer.env
#        and set INGEST_URL and INGEST_TOKEN (chmod 600)
#   3. Enable: Configuration -> General Settings -> Advanced -> User Init Scripts
#   4. Enable: Configuration -> Connectivity -> Web Services -> Web Dashboard
#
# Zero writes to microSD (uses /tmp tmpfs only); skips immediately when Wi-Fi is offline.

umask 077
PUSH_CLIENT_VERSION="1.3.1"

if SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" 2>/dev/null && pwd); then
    :
else
    SCRIPT_DIR="/run/muos/storage/init"
fi

if [ -n "${MUOS_OBSERVER_ENV:-}" ]; then
    ENV_FILE="$MUOS_OBSERVER_ENV"
elif [ -r "${SCRIPT_DIR}/muos-observer.env" ]; then
    ENV_FILE="${SCRIPT_DIR}/muos-observer.env"
elif [ -r "/run/muos/storage/init/muos-observer.env" ]; then
    ENV_FILE="/run/muos/storage/init/muos-observer.env"
else
    ENV_FILE="/mnt/mmc/MUOS/init/muos-observer.env"
fi
PID_FILE="/tmp/muos-observer-push.pid"

# Self-daemonize when invoked by muOS User Init Scripts so boot is never blocked.
if [ "${1:-}" != "--daemon" ]; then
    "$0" --daemon >/dev/null 2>&1 &
    exit 0
fi

# Single-instance guard.
if [ -f "$PID_FILE" ]; then
    OLD_PID=$(cat "$PID_FILE" 2>/dev/null || true)
    if [ -n "$OLD_PID" ] && kill -0 "$OLD_PID" 2>/dev/null; then
        exit 0
    fi
fi
echo $$ > "$PID_FILE"

cleanup() {
    rm -f "$PID_FILE" /tmp/muos-push-*.json
}
trap cleanup EXIT
trap 'exit 0' INT TERM

if [ -r "$ENV_FILE" ]; then
    # shellcheck disable=SC1090
    . "$ENV_FILE"
fi

: "${INGEST_URL:=}"
: "${INGEST_TOKEN:=}"
: "${LOCAL_URL:=http://127.0.0.1}"
: "${PUSH_INTERVAL:=30}"
: "${DETAIL_EVERY:=4}"
: "${SITE:=}"
: "${CURL_TIMEOUT:=5}"

case "$PUSH_INTERVAL" in ''|*[!0-9]*|0) PUSH_INTERVAL=30 ;; esac
case "$DETAIL_EVERY" in ''|*[!0-9]*|0) DETAIL_EVERY=4 ;; esac
case "$CURL_TIMEOUT" in ''|*[!0-9]*|0) CURL_TIMEOUT=5 ;; esac
SITE=$(printf '%s' "$SITE" | tr -cd 'A-Za-z0-9._-')

if [ -z "$INGEST_URL" ] || [ -z "$INGEST_TOKEN" ]; then
    exit 0
fi

has_default_route() {
    if command -v ip >/dev/null 2>&1; then
        ip route show default 2>/dev/null | grep -q .
        return $?
    fi
    grep -q '[[:blank:]]00000000[[:blank:]]' /proc/net/route 2>/dev/null
}

read_state_json() {
    name="$1"
    out="$2"
    if [ -r "/run/muos/state/${name}" ]; then
        cp "/run/muos/state/${name}" "$out" 2>/dev/null && return 0
    fi
    curl -fsS -m 2 "${LOCAL_URL}/state/${name}" -o "$out" 2>/dev/null
}

file_hash() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" 2>/dev/null | awk '{print $1}'
    elif command -v md5sum >/dev/null 2>&1; then
        md5sum "$1" 2>/dev/null | awk '{print $1}'
    else
        wc -c < "$1" 2>/dev/null
    fi
}

TICK=0
NEED_DETAIL=1
LAST_TRACKER_HASH=""

while true; do
    if has_default_route; then
        STATUS_TMP="/tmp/muos-push-status.json"
        DETAIL_TMP="/tmp/muos-push-detail.json"
        TRACKER_TMP="/tmp/muos-push-tracker.json"
        BODY_TMP="/tmp/muos-push-body.json"

        if read_state_json "status.json" "$STATUS_TMP" && [ -s "$STATUS_TMP" ]; then
            INCLUDE_DETAIL=0
            if [ "$NEED_DETAIL" -eq 1 ] || [ $((TICK % DETAIL_EVERY)) -eq 0 ]; then
                if read_state_json "detail.json" "$DETAIL_TMP" && [ -s "$DETAIL_TMP" ]; then
                    INCLUDE_DETAIL=1
                fi
            fi

            INCLUDE_TRACKER=0
            CUR_TRACKER_HASH=""
            if read_state_json "tracker.json" "$TRACKER_TMP" && [ -s "$TRACKER_TMP" ]; then
                CUR_TRACKER_HASH=$(file_hash "$TRACKER_TMP")
                if [ -z "$LAST_TRACKER_HASH" ] || [ "$CUR_TRACKER_HASH" != "$LAST_TRACKER_HASH" ]; then
                    INCLUDE_TRACKER=1
                fi
            fi

            # Build envelope using raw valid JSON fragments directly (no jq/python needed).
            {
                printf '{"site":"%s","client_version":"%s","status":' "$SITE" "$PUSH_CLIENT_VERSION"
                cat "$STATUS_TMP"
                if [ "$INCLUDE_DETAIL" -eq 1 ]; then
                    printf ',"detail":'
                    cat "$DETAIL_TMP"
                fi
                if [ "$INCLUDE_TRACKER" -eq 1 ]; then
                    printf ',"tracker":'
                    cat "$TRACKER_TMP"
                fi
                printf '}\n'
            } > "$BODY_TMP"

            HTTP_CODE=$(gzip -c "$BODY_TMP" | curl -sS -o /dev/null -w "%{http_code}" \
                -m "$CURL_TIMEOUT" \
                -X POST \
                -H "Authorization: Bearer ${INGEST_TOKEN}" \
                -H "Content-Encoding: gzip" \
                -H "Content-Type: application/json" \
                --data-binary @- \
                "$INGEST_URL" 2>/dev/null) || HTTP_CODE="000"

            if [ "$HTTP_CODE" = "202" ] || [ "$HTTP_CODE" = "200" ]; then
                if [ "$INCLUDE_DETAIL" -eq 1 ]; then
                    NEED_DETAIL=0
                fi
                if [ "$INCLUDE_TRACKER" -eq 1 ] && [ -n "$CUR_TRACKER_HASH" ]; then
                    LAST_TRACKER_HASH="$CUR_TRACKER_HASH"
                fi
                TICK=$((TICK + 1))
            elif [ "$HTTP_CODE" = "422" ]; then
                # Server restarted and asked for detail.json to re-verify identity.
                NEED_DETAIL=1
            fi
        fi
    fi

    sleep "$PUSH_INTERVAL"
done
