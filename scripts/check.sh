#!/bin/sh
# From the project root: no arguments = full suite, otherwise test named packages.
set -eu
export GOTOOLCHAIN=local GOPROXY=off
log=$(mktemp /tmp/dao1c-check.XXXXXXXX)
trap 'rm -f "$log"' EXIT

run() {
    if "$@" >"$log" 2>&1; then
        printf 'OK: %s\n' "$*"
    else
        status=$?
        trap - EXIT
        printf 'FAIL (%s): %s\n' "$status" "$*" >&2
        tail -n 40 "$log" >&2
        printf 'Полный журнал: %s (удалите после разбора)\n' "$log" >&2
        exit "$status"
    fi
}

if [ "$#" -eq 0 ]; then
    run go test -count=1 ./...
    run go vet ./...
else
    run go test "$@"
fi
