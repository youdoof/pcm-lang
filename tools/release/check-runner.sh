#!/bin/bash
# Fail unless this GitHub runner is the platform its job names, and the Go
# toolchain on it runs natively: a program that passes under emulation proves
# nothing about the real system.
# Usage: check-runner.sh GOOS GOARCH
set -euo pipefail
want="$1/$2"

refuse() {
    echo "check-runner: this job needs $want, but $*." >&2
    exit 1
}

case "$RUNNER_OS" in
Linux) os=linux ;;
Windows) os=windows ;;
macOS) os=darwin ;;
*) os=unknown ;;
esac
case "$RUNNER_ARCH" in
X64) arch=amd64 ;;
ARM64) arch=arm64 ;;
*) arch=unknown ;;
esac
[ "$os/$arch" = "$want" ] || refuse "the runner is $RUNNER_OS $RUNNER_ARCH"

host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
[ "$host" = "$want" ] || refuse "Go runs as $host"

echo "check-runner: native $want"
