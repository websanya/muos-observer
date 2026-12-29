#!/bin/sh
# muos-observer push daemon for muOS Andromeda 2606 and Supernova 2612 (BusyBox / POSIX sh)
#
# Install on handheld:
#   Option A (recommended, no SSH): build a .muxzip with `muos-observer pack-muxzip`,
#     copy it to /ARCHIVE on your SD card, and install via Applications -> Archive Manager.
#   Option B (manual SSH):
#     1. Copy this file to /run/muos/storage/init/ (2606) or
#        /run/muos/storage/hook/startup/ (2612) as muos-observer-push.sh (chmod +x)
#     2. Copy scripts/muos-observer.env.example beside it as muos-observer.env
#        and set INGEST_URL and INGEST_TOKEN (chmod 600)
#   3. Enable User Init Scripts (2606) or User Hook Scripts (2612)
#   4. Enable: Configuration -> Connectivity -> Web Services -> Web Dashboard
#
# Zero writes to microSD (uses /tmp tmpfs only); skips immediately when Wi-Fi is offline.

umask 077
PUSH_CLIENT_VERSION="1.5.0"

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
WAKE_TMP="/tmp/muos-push-wake.json"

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
    rm -f "$PID_FILE" "$WAKE_TMP" /tmp/muos-push-*.json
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
: "${WAKE_TRACE_PATH:=/opt/muos/log/wake.trace}"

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
    for state_dir in "/run/muos/landing/state" "/run/muos/state"; do
        if [ -r "${state_dir}/${name}" ]; then
            cp "${state_dir}/${name}" "$out" 2>/dev/null && return 0
        fi
    done
    curl -fsS -m 2 "${LOCAL_URL}/state/${name}" -o "$out" 2>/dev/null
}

# Supernova updates these files only after the dashboard's active signal.
refresh_landing_state() {
    landing_state=/run/muos/landing/state
    [ -d "$landing_state" ] || return 2
    old_status=$(stat -c %i "$landing_state/status.json" 2>/dev/null || true)
    old_detail=$(stat -c %i "$landing_state/detail.json" 2>/dev/null || true)
    LANDING_DETAIL_FRESH=0
    touch /run/muos/landing/active 2>/dev/null || return 1
    remaining=8
    while :; do
        new_status=$(stat -c %i "$landing_state/status.json" 2>/dev/null || true)
        new_detail=$(stat -c %i "$landing_state/detail.json" 2>/dev/null || true)
        if [ -n "$new_detail" ] && [ "$new_detail" != "$old_detail" ] && [ -s "$landing_state/detail.json" ]; then
            LANDING_DETAIL_FRESH=1
        fi
        if [ ! -e /run/muos/landing/active ] && [ -n "$new_status" ] &&
            [ "$new_status" != "$old_status" ] && [ -s "$landing_state/status.json" ] &&
            [ "$LANDING_DETAIL_FRESH" -eq 1 ]; then
            return 0
        fi
        [ "$remaining" -gt 0 ] || break
        sleep 1
        remaining=$((remaining - 1))
    done
    [ ! -e /run/muos/landing/active ] && [ -n "$new_status" ] &&
        [ "$new_status" != "$old_status" ] && [ -s "$landing_state/status.json" ]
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

# Emit the last 60 lines of wake.trace as a JSON array of escaped strings.
# Uses tail -n 60 so memory stays bounded, and pure POSIX awk: escapes
# backslash, quote, CR and TAB; strips every other ASCII control byte (0x01..0x1f).
wake_trace_json() {
    tail -n 60 "$1" | LC_ALL=C awk '
    BEGIN { printf "[" }
    {
        if (NR > 1) printf ","
        printf "\"%s\"", jesc($0)
    }
    END { printf "]\n" }
    function jesc(s,  i, c, o, n) {
        o = ""
        n = length(s)
        for (i = 1; i <= n; i++) {
            c = substr(s, i, 1)
            if (c == "\\") { o = o "\\\\"; continue }
            if (c == "\"") { o = o "\\\""; continue }
            if (c == "\t") { o = o "\\t"; continue }
            if (c == "\r") { o = o "\\r"; continue }
            if (c < " ") continue
            o = o c
        }
        return o
    }
    '
}

# Send the header on stdin so the token stays out of the process list.
push_once() {
    case "$INGEST_TOKEN" in ''|*[[:cntrl:]]*) return 1 ;; esac
    (
        body_gz=$(mktemp /tmp/muos-push.XXXXXX) || exit 1
        trap 'rm -f "$body_gz"' EXIT
        trap 'exit 1' HUP INT TERM
        gzip -c "$BODY_TMP" > "$body_gz" && [ -s "$body_gz" ] || exit 1
        printf 'Authorization: Bearer %s\n' "$INGEST_TOKEN" |
            curl -q -sS -o /dev/null -w "%{http_code}" -m "$CURL_TIMEOUT" \
                --header @- -H "Content-Encoding: gzip" -H "Content-Type: application/json" \
                --data-binary "@$body_gz" "$INGEST_URL" 2>/dev/null
    )
}

TICK=0
NEED_DETAIL=1
LAST_TRACKER_HASH=""
LAST_WAKE_HASH=""

while true; do
    if has_default_route; then
        STATUS_TMP="/tmp/muos-push-status.json"
        DETAIL_TMP="/tmp/muos-push-detail.json"
        TRACKER_TMP="/tmp/muos-push-tracker.json"
        BODY_TMP="/tmp/muos-push-body.json"

        LANDING_DETAIL_FRESH=1
        refresh_landing_state
        REFRESH_RESULT=$?
        if [ "$REFRESH_RESULT" -eq 0 ]; then
            cp /run/muos/landing/state/status.json "$STATUS_TMP" 2>/dev/null || : > "$STATUS_TMP"
        elif [ "$REFRESH_RESULT" -eq 2 ]; then
            read_state_json "status.json" "$STATUS_TMP" || : > "$STATUS_TMP"
        else
            : > "$STATUS_TMP"
        fi
        if [ -s "$STATUS_TMP" ]; then
            INCLUDE_DETAIL=0
            if [ "$NEED_DETAIL" -eq 1 ] || [ $((TICK % DETAIL_EVERY)) -eq 0 ]; then
                if [ "$REFRESH_RESULT" -eq 0 ]; then
                    cp /run/muos/landing/state/detail.json "$DETAIL_TMP" 2>/dev/null || : > "$DETAIL_TMP"
                else
                    read_state_json "detail.json" "$DETAIL_TMP" || : > "$DETAIL_TMP"
                fi
                if [ "$LANDING_DETAIL_FRESH" -eq 1 ] && [ -s "$DETAIL_TMP" ]; then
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

            INCLUDE_WAKE=0
            CUR_WAKE_HASH=""
            if [ -r "$WAKE_TRACE_PATH" ] && [ -s "$WAKE_TRACE_PATH" ]; then
                if wake_trace_json "$WAKE_TRACE_PATH" > "$WAKE_TMP"; then
                    WAKE_SIZE=$(wc -c < "$WAKE_TMP" 2>/dev/null | tr -d ' \n') || WAKE_SIZE=""
                    case "$WAKE_SIZE" in ''|*[!0-9]*) WAKE_SIZE=0 ;; esac
                    WAKE_END=$(tail -c 2 "$WAKE_TMP" 2>/dev/null | tr -d ' \n')
                    if [ "$WAKE_SIZE" -gt 0 ] && [ "$WAKE_SIZE" -le 32768 ] && [ "$WAKE_END" = "]" ]; then
                        CUR_WAKE_HASH=$(file_hash "$WAKE_TMP")
                    else
                        # Truncated (full tmpfs) or oversized fragment: skip wake_trace
                        # this tick; CUR_WAKE_HASH stays empty so INCLUDE_WAKE stays 0.
                        rm -f "$WAKE_TMP"
                    fi
                fi
                if [ -n "$CUR_WAKE_HASH" ] && { [ -z "$LAST_WAKE_HASH" ] || [ "$CUR_WAKE_HASH" != "$LAST_WAKE_HASH" ]; }; then
                    INCLUDE_WAKE=1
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
                if [ "$INCLUDE_WAKE" -eq 1 ] && [ -s "$WAKE_TMP" ]; then
                    printf ',"wake_trace":'
                    cat "$WAKE_TMP"
                fi
                printf '}\n'
            } > "$BODY_TMP"

            HTTP_CODE=$(push_once) || HTTP_CODE="000"

            if [ "$HTTP_CODE" = "202" ] || [ "$HTTP_CODE" = "200" ]; then
                if [ "$INCLUDE_DETAIL" -eq 1 ]; then
                    NEED_DETAIL=0
                fi
                if [ "$INCLUDE_TRACKER" -eq 1 ] && [ -n "$CUR_TRACKER_HASH" ]; then
                    LAST_TRACKER_HASH="$CUR_TRACKER_HASH"
                fi
                if [ "$INCLUDE_WAKE" -eq 1 ] && [ -n "$CUR_WAKE_HASH" ]; then
                    LAST_WAKE_HASH="$CUR_WAKE_HASH"
                fi
                TICK=$((TICK + 1))
            elif [ "$HTTP_CODE" = "400" ] || [ "$HTTP_CODE" = "413" ]; then
                # Bad/oversized payload: advance the wake hash so status/detail/tracker
                # pushes are not blocked forever by one oversized wake fragment.
                if [ "$INCLUDE_WAKE" -eq 1 ] && [ -n "$CUR_WAKE_HASH" ]; then
                    LAST_WAKE_HASH="$CUR_WAKE_HASH"
                fi
            elif [ "$HTTP_CODE" = "422" ]; then
                # Server restarted and asked for detail.json to re-verify identity.
                NEED_DETAIL=1
                LAST_TRACKER_HASH=""
                # Store was likely wiped/reseeded; re-ingest wake.trace from scratch.
                LAST_WAKE_HASH=""
            fi
        fi
    fi

    sleep "$PUSH_INTERVAL"
done
