#!/bin/sh
set -eu

test_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
scratch=$(mktemp -d)
server_pid=
cleanup() {
    if [ -n "$server_pid" ]; then
        kill "$server_pid" 2>/dev/null || :
        wait "$server_pid" 2>/dev/null || :
    fi
    rm -rf "$scratch"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

(cd "$test_dir/../project_02_source" && "${LAB2_GO:-go}" build -o "$scratch/notes" ./cmd/notes)
cd "$scratch"
./notes serve -listen 127.0.0.1:0 -db server.json > server.log 2>&1 &
server_pid=$!
origin=
for attempt in 1 2 3 4 5 6 7 8 9 10; do
    origin=$(sed -n 's/^Listening at //p' server.log)
    [ -n "$origin" ] && break
    [ "$attempt" -eq 10 ] || sleep 1
done
if [ -z "$origin" ]; then
    cat server.log >&2
    exit 1
fi

alice() { ./notes -server "$origin" -profile alice.json "$@"; }
bob()   { ./notes -server "$origin" -profile bob.json "$@"; }

printf '%s\n' 'alice-smoke-password' | alice register alice
printf '%s\n' 'bob-smoke-password'   | bob register bob
printf '%s\n' 'alice-smoke-password' | alice login alice
printf '%s\n' 'bob-smoke-password'   | bob login bob
printf 'Lab 02\000\377\n' > initial.bin
note_id=$(alice upload initial.bin)
alice list | awk -v id="$note_id" '$1 == "note" && $2 == id {found=1} END {exit !found}'
alice download "$note_id" owner.bin
cmp initial.bin owner.bin
bob_key=$(bob key)
alice_key=$(alice key)
link=$(alice share "$note_id" bob "$bob_key" 2m)
bob receive "$link" alice "$alice_key" received.bin
cmp initial.bin received.bin
alice revoke "${link##*/}"
if bob receive "$link" alice "$alice_key" revoked.bin > revoked.log 2>&1; then
    printf 'Revoked link was accepted\n' >&2
    exit 1
fi
awk '/HTTP 404/ {found=1} END {exit !found}' revoked.log
test ! -e revoked.bin
alice delete "$note_id"
alice logout
bob logout
printf 'PASS: build, CLI upload/download, authenticated sharing, revocation and logout\n'
