#!/bin/bash
# Offline checks for the scripts that ci.yml and release.yml build and test each
# platform with: platforms.sh, check-runner.sh and build.sh. Usage: make check-scripts.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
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

# --- platforms.sh: which platforms a run covers.
linux_amd64='{"goos":"linux","goarch":"amd64","runner":"ubuntu-latest","exe":""}'
windows_amd64='{"goos":"windows","goarch":"amd64","runner":"windows-latest","exe":".exe"}'
linux_arm64='{"goos":"linux","goarch":"arm64","runner":"ubuntu-24.04-arm","exe":""}'
windows_arm64='{"goos":"windows","goarch":"arm64","runner":"windows-11-arm","exe":".exe"}'
darwin_amd64='{"goos":"darwin","goarch":"amd64","runner":"macos-26-intel","exe":""}'
darwin_arm64='{"goos":"darwin","goarch":"arm64","runner":"macos-26","exe":""}'
two="[$linux_amd64,$windows_amd64]"
six="[$linux_amd64,$windows_amd64,$linux_arm64,$windows_arm64,$darwin_amd64,$darwin_arm64]"

platforms() { bash "$here/platforms.sh" "$@" 2>&1 || echo "exit $?"; }
check "a branch push covers Linux and Windows amd64" "$two" "$(platforms push)"
check "a dispatched run covers six platforms" "$six" "$(platforms workflow_dispatch)"
check "all covers six platforms" "$six" "$(platforms all)"
check "another event is refused" \
    "platforms: no platforms for 'schedule'; use push, workflow_dispatch or all.
exit 1" "$(platforms schedule)"

# --- check-runner.sh: the runner is the platform its job names. RUNNER_OS and
# RUNNER_ARCH are GitHub's variables; the stub stands in for the Go toolchain.
mkdir "$tmp/bin"
cat >"$tmp/bin/go" <<'STUB'
#!/bin/sh
case "$*" in
"env GOHOSTOS") echo "$STUB_OS" ;;
"env GOHOSTARCH") echo "$STUB_ARCH" ;;
*) exit 9 ;;
esac
STUB
chmod +x "$tmp/bin/go"
# runner RUNNER_OS RUNNER_ARCH GOHOSTOS GOHOSTARCH -- GOOS GOARCH
runner() {
    PATH="$tmp/bin:$PATH" RUNNER_OS="$1" RUNNER_ARCH="$2" STUB_OS="$3" STUB_ARCH="$4" \
        bash "$here/check-runner.sh" "$6" "$7" 2>&1 || echo "exit $?"
}
check "a Linux x64 runner" "check-runner: native linux/amd64" \
    "$(runner Linux X64 linux amd64 -- linux amd64)"
check "a Windows arm64 runner" "check-runner: native windows/arm64" \
    "$(runner Windows ARM64 windows arm64 -- windows arm64)"
check "a macOS arm64 runner" "check-runner: native darwin/arm64" \
    "$(runner macOS ARM64 darwin arm64 -- darwin arm64)"
check "the wrong processor is refused" \
    "check-runner: this job needs darwin/amd64, but the runner is macOS ARM64.
exit 1" "$(runner macOS ARM64 darwin arm64 -- darwin amd64)"
check "the wrong system is refused" \
    "check-runner: this job needs windows/arm64, but the runner is Linux ARM64.
exit 1" "$(runner Linux ARM64 linux arm64 -- windows arm64)"
check "an emulated Go toolchain is refused" \
    "check-runner: this job needs windows/arm64, but Go runs as windows/amd64.
exit 1" "$(runner Windows ARM64 windows amd64 -- windows arm64)"

# --- build.sh: the release flags, checked on a program that runs here and on
# one for another platform.
cd "$here/../.."
host_os="$(go env GOHOSTOS)" host_arch="$(go env GOHOSTARCH)"
# setting FILE KEY: one build setting that the program FILE records.
setting() { go version -m "$1" | awk -v key="$2=" '$1 == "build" && index($2, key) == 1 { print substr($2, length(key) + 1) }'; }
for tool in pcm-lint pcm-fmt; do
    bash "$here/build.sh" "$host_os" "$host_arch" v0.0.0-test "$tmp/out/$tool" "$tool" ||
        echo "build.sh exited $?" >&2
    check "$tool --version reports the stamp" "$tool v0.0.0-test" \
        "$("$tmp/out/$tool" --version 2>&1 || true)"
    check "$tool holds no symbol table" "no symbols" \
        "$(go tool nm "$tmp/out/$tool" 2>&1 | grep -o 'no symbols' || true)"
done
bash "$here/build.sh" windows arm64 v0.0.0-test "$tmp/out/pcm-lint.exe" pcm-lint ||
    echo "build.sh exited $?" >&2
check "a build for another platform" "windows/arm64 cgo=0 trimpath=true" \
    "$(setting "$tmp/out/pcm-lint.exe" GOOS)/$(setting "$tmp/out/pcm-lint.exe" GOARCH) cgo=$(setting "$tmp/out/pcm-lint.exe" CGO_ENABLED) trimpath=$(setting "$tmp/out/pcm-lint.exe" -trimpath)"

[ "$fails" -eq 0 ] || { echo "platforms-test: $fails case(s) failed." >&2; exit 1; }
