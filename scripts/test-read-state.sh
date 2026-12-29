#!/bin/sh
# Functions loaded by eval below call the curl test doubles.
# shellcheck disable=SC2329
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/landing/state" "$tmp/state"
sed "s|/run/muos/landing/state|$tmp/landing/state|g; s|/run/muos/landing/active|$tmp/landing/active|g; s|/run/muos/state|$tmp/state|g" "$root/scripts/muos-push.sh" > "$tmp/script"
eval "$(sed -n '/^read_state_json()/,/^}/p' "$tmp/script")"
export LOCAL_URL=http://example.invalid
curl() { printf '%s\n' http > "$tmp/out"; }
printf '%s\n' supernova > "$tmp/landing/state/status.json"
printf '%s\n' andromeda > "$tmp/state/status.json"
read_state_json status.json "$tmp/out"
[ "$(cat "$tmp/out")" = supernova ]
rm "$tmp/landing/state/status.json"
read_state_json status.json "$tmp/out"
[ "$(cat "$tmp/out")" = andromeda ]
rm "$tmp/state/status.json"
read_state_json status.json "$tmp/out"
[ "$(cat "$tmp/out")" = http ]

eval "$(sed -n '/^refresh_landing_state()/,/^}/p' "$tmp/script")"
# The handheld uses BusyBox stat. Match its inode query on macOS.
if [ "$(uname -s)" = Darwin ]; then
    stat() { command stat -f '%i' "$3"; }
fi
printf '%s\n' stale > "$tmp/landing/state/status.json"
printf '%s\n' detail > "$tmp/landing/state/detail.json"
step=0
sleep() {
    step=$((step + 1))
    case "$step" in
        1) rm -f "$tmp/landing/active" ;;
        2) printf '%s\n' fresh > "$tmp/landing/state/.status"; mv "$tmp/landing/state/.status" "$tmp/landing/state/status.json" ;;
        3) printf '%s\n' detail > "$tmp/landing/state/.detail"; mv "$tmp/landing/state/.detail" "$tmp/landing/state/detail.json" ;;
    esac
}
refresh_landing_state
[ "$step" -eq 3 ] && [ "$LANDING_DETAIL_FRESH" -eq 1 ]
[ "$(cat "$tmp/landing/state/status.json")" = fresh ]
step=3
if refresh_landing_state; then exit 1; fi
(
    before=$step
    touch() { return 1; }
    if refresh_landing_state; then exit 1; else [ "$?" -eq 1 ]; fi
    [ "$step" -eq "$before" ]
)
(
    # A status published during the last wait still belongs to this cycle.
    step=0
    sleep() {
        step=$((step + 1))
        [ "$step" -eq 8 ] || return 0
        [ -e "$tmp/landing/active" ] || return 0
        rm "$tmp/landing/active"
        printf 'new status\n' > "$tmp/landing/state/.new"
        mv "$tmp/landing/state/.new" "$tmp/landing/state/status.json"
    }
    refresh_landing_state
    [ "$step" -eq 8 ]
    [ "$LANDING_DETAIL_FRESH" -eq 0 ]
)
rm -rf "$tmp/landing/state"
if refresh_landing_state; then exit 1; else [ "$?" -eq 2 ]; fi

eval "$(sed -n '/^push_once()/,/^}/p' "$tmp/script")"
BODY_TMP=$tmp/out
INGEST_TOKEN='legacy:synthetic+test/token=='
INGEST_URL=https://example.invalid/ingest
CURL_TIMEOUT=2
curl() {
    case "$*" in *"$INGEST_TOKEN"*) return 1 ;; esac
    IFS= read -r header || return 1
    [ "$header" = "Authorization: Bearer $INGEST_TOKEN" ] || return 1
    [ "$1" = -q ] || return 1
    case " $* " in *" -m $CURL_TIMEOUT "*) ;; *) return 1 ;; esac
    while [ "$#" -gt 1 ]; do
        case "$1" in
            --header) [ "$2" = @- ] || return 1; touch "$tmp/header" ;;
            --data-binary) printf '%s\n' "${2#@}" > "$tmp/path"; gzip -dc "${2#@}" > "$tmp/body" || return 1 ;;
        esac
        shift
    done
    [ "$1" = "$INGEST_URL" ] || return 1
    printf '202'
}
[ "$(push_once)" = 202 ]
[ -f "$tmp/header" ] && cmp "$tmp/body" "$BODY_TMP" || exit 1
[ ! -e "$(cat "$tmp/path")" ]
curl() { touch "$tmp/unexpected-upload"; cat >/dev/null; printf '202'; }
INGEST_TOKEN='invalid
header'
if push_once; then exit 1; fi
[ ! -e "$tmp/unexpected-upload" ]
INGEST_TOKEN=synthetic
gzip() { printf 'partial'; return 1; }
if push_once; then exit 1; fi
[ ! -e "$tmp/unexpected-upload" ]
