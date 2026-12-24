#!/bin/bash
# Offline check that an installed node_modules cannot fail `make verify`: some
# npm packages ship Go files, badly formatted or broken ones included. It runs
# the real check-fmt and Go's own file search in a throwaway copy that holds
# such a package. Usage: make check-scripts.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fails=0

# check NAME WANT GOT: require GOT to equal WANT.
check() {
    if [ "$2" = "$3" ]; then
        echo "ok   $1"
    else
        printf 'FAIL %s\n  want: %s\n  got:  %s\n' "$1" "$2" "$3" >&2
        fails=$((fails + 1))
    fi
}

cp "$root/Makefile" "$root/go.mod" "$work"
mkdir -p "$work/own" "$work/editors/vscode/node_modules/bad"
cp "$root/editors/vscode/go.mod" "$work/editors/vscode/" 2>/dev/null || true
echo 'package own' >"$work/own/own.go"
echo 'package   bad; func (' >"$work/editors/vscode/node_modules/bad/bad.go"
cd "$work"

fmt() { make --no-print-directory check-fmt 2>&1 || true; }
check "check-fmt skips node_modules" "" "$(fmt)"
check "go ./... skips node_modules" "pcm-lang/own" "$(go list ./... 2>&1 || true)"
printf 'package own\nvar  x int\n' >own/own.go
check "check-fmt still reports our own files" "gofmt needed on:
./own/own.go" "$(fmt | grep -v '^make')"

[ "$fails" -eq 0 ] || { echo "node-modules-test: $fails case(s) failed." >&2; exit 1; }
