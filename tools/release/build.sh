#!/bin/bash
# Build one tool with the release flags, stamping VERSION as its --version
# value. -s -w leave out the symbol table and debug data, which users of a
# released program do not need.
# Usage, from the repository root: build.sh GOOS GOARCH VERSION OUTPUT TOOL
set -euo pipefail
goos="$1" goarch="$2" version="$3" output="$4" tool="$5"

# GOAMD64 has no effect on an arm64 build.
CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" GOAMD64=v1 \
    go build -buildvcs=false -trimpath \
    -ldflags "-s -w -X main.version=$version" -o "$output" "./cmd/$tool"
