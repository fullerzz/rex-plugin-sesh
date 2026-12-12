#!/usr/bin/env bash
# Exercise destructive picker keys only on a private Rex Unix socket.
set -euo pipefail
umask 077
binary="${1:?absolute checkout required}/bin/rex-sesh"
proof=${2:?new evidence directory required}
mkdir "$proof"
exec 2>"$proof/commands.log"
set -x
"$binary" --version > "$proof/version"
git -C "$1" rev-parse HEAD > "$proof/revision"
shasum -a 256 "$binary" > "$proof/binary.sha256"
rex_bin=$(command -v rex)
work=$(mktemp -d /tmp/rex-close.XXXXXXXX)
pid=
cleanup() {
    status=$?
    if [[ -n $pid ]]; then
        kill "$pid" || true
        wait "$pid" || true
    fi
    rm -rf "$work"
    echo "$status" > "$proof/exit"
}
trap cleanup EXIT
unset REX_BLOCK REX_SESSION REX_CLIENT REX_SESH_PICKER
export HOME="$work" REX_SERVER="unix://$work/socket" REX_CONFIG="$work/init.lua"
export REX_SESH_STATE_DIR="$work/state" _ZO_DATA_DIR="$work"
touch "$REX_CONFIG"
echo 'version = 1' > "$work/config.toml"
"$rex_bin" server run --listen "$REX_SERVER" --state-dir "$work/server" \
    --restore=false --config "$REX_CONFIG" > "$proof/server.log" 2>&1 &
pid=$!
private_rex() {
    "$rex_bin" --autostart=false -S "$REX_SERVER" "$@"
}
for _ in {1..50}; do
    [[ -S $work/socket ]] && break
    sleep .1
done
[[ -S $work/socket ]]
private_rex whoami --json | jq -e --arg endpoint "$REX_SERVER" \
    'select(.endpoint == $endpoint and .session_count == 0) | {endpoint, session_count}' > "$proof/doctor.json"
first=$(private_rex new duplicate --shell none -- /bin/sleep 90)
second=$(private_rex new duplicate --shell none -- /bin/sleep 90)
picker=$(private_rex new picker-test --shell none -- /usr/bin/env \
    REX_SESH_REDUCE_MOTION=1 REX_SESH_REX_BIN="$rex_bin" REX_SERVER="$REX_SERVER" \
    /bin/sh -c '"$1" picker --config "$2"; echo $? > "$3"' sh "$binary" "$work/config.toml" "$proof/picker.exit")
private_rex ls --json > "$proof/before.json"
frame() {
    for _ in {1..60}; do
        private_rex capture -s "$picker" --trim > "$proof/$1.txt"
        if grep -Fq "$2" "$proof/$1.txt" && ! grep -Fq 'Resolving hosts' "$proof/$1.txt" &&
            { [[ -z ${3:-} ]] || ! grep -Fq "$3" "$proof/$1.txt"; }; then
            return
        fi
        sleep .1
    done
    return 1
}
frame initial 'ctrl+x close'
private_rex send-key -s "$picker" f2
frame settings 'REX SESH / SETTINGS'
private_rex send-key -s "$picker" esc
frame restored 'ctrl+x close'
private_rex send -s "$picker" picker-test
frame self '1/1'
private_rex send-key -s "$picker" ctrl+x
frame protected 'Cannot close the session running the picker'
private_rex send-key -s "$picker" ctrl+u
frame cleared '1/3'
private_rex send -s "$picker" duplicate
frame filtered '1/2'
private_rex send-key -s "$picker" ctrl+j
frame focused '1/2'
private_rex send-key -s "$picker" ctrl+j
frame moved '2/2'
for step in cancel confirm; do
    private_rex send-key -s "$picker" ctrl+x
    frame "$step" 'y close'
    grep -Fq 'Close "duplicate"?' "$proof/$step.txt"
    grep -Fq "$second" "$proof/$step.txt"
    if [[ $step == cancel ]]; then
        private_rex send-key -s "$picker" esc
        frame cancelled '2/2' 'y close'
        private_rex ls --json > "$proof/cancelled.json"
        jq -e --arg a "$first" --arg b "$second" \
            '[.sessions[].session_id] | contains([$a,$b])' "$proof/cancelled.json"
    fi
done
private_rex send -s "$picker" y
frame refreshed '1/1'
grep -Fq duplicate "$proof/refreshed.txt"
private_rex ls --json > "$proof/after.json"
jq -e --arg a "$first" --arg p "$picker" \
    '([.sessions[].session_id] | sort) == ([$a,$p] | sort)' "$proof/after.json"
private_rex send-key -s "$picker" esc
for _ in {1..50}; do
    if [[ -s $proof/picker.exit ]]; then
        grep -qx 0 "$proof/picker.exit"
        exit 0
    fi
    sleep .1
done
exit 1
