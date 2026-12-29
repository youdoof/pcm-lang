#!/bin/bash
# Offline checks for the scripts that ci.yml and release.yml build and test each
# platform with: platforms.sh, check-runner.sh and build.sh. Then the
# tags that vsix.sh refuses. Usage: make check-scripts.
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
two="[$linux_amd64,$windows_amd64]"
four="[$linux_amd64,$windows_amd64,$linux_arm64,$windows_arm64]"

platforms() { bash "$here/platforms.sh" "$@" 2>&1 || echo "exit $?"; }
check "a branch push covers Linux and Windows amd64" "$two" "$(platforms push)"
check "a dispatched run covers four platforms" "$four" "$(platforms workflow_dispatch)"
check "all covers four platforms" "$four" "$(platforms all)"
check "another event is refused" \
    "platforms: no platforms for 'schedule'; use push, workflow_dispatch or all.
exit 1" "$(platforms schedule)"

# The workflows take their runners from platforms.sh. Only the jobs that need no
# particular platform name one, and it is ubuntu-latest. The one exception is the
# job pygments of ci.yml and release.yml: it has to name ubuntu-24.04, as a comment
# in ci.yml explains.
# runner_faults DIR: every other line in the workflows of DIR with a runner label.
runner_faults() {
    (cd "$1" && awk '
        /^[^ #]/ { job = "" }
        /^  [^ #]/ { job = $1 }
        /(windows|macos|ubuntu)-([0-9]|latest)/ {
            want = job == "pygments:" ? "ubuntu-24.04" : "ubuntu-latest"
            if ($0 != "    runs-on: " want) print FILENAME ":" job $0
        }' ./*.yml | sed 's|^\./||')
}
workflows="$here/../../.github/workflows"
check "no workflow lists runners itself" "" "$(runner_faults "$workflows")"
# with_runner FILE JOB LABEL: the faults once JOB of the workflow FILE names LABEL.
with_runner() {
    rm -rf "$tmp/workflows"
    cp -R "$workflows" "$tmp/workflows"
    sed -i "/^  $2:\$/,/^    runs-on:/s/^    runs-on:.*/    runs-on: $3/" "$tmp/workflows/$1"
    runner_faults "$tmp/workflows"
}
check "another job of ci.yml may not pin a runner" "ci.yml:verify:    runs-on: ubuntu-24.04" \
    "$(with_runner ci.yml verify ubuntu-24.04)"
check "a job of release.yml may not pin a runner" "release.yml:verify:    runs-on: ubuntu-24.04" \
    "$(with_runner release.yml verify ubuntu-24.04)"
for file in ci.yml release.yml; do
    check "the pygments job of $file may name no other runner" "$file:pygments:    runs-on: ubuntu-22.04" \
        "$(with_runner "$file" pygments ubuntu-22.04)"
done

# Both workflows check the lexer on the same Python versions, and release.yml
# uploads the wheel of the last one, the newest. Without that match a release run
# would have no wheel to publish.
# python_versions DIR: the versions in ci.yml, in release.yml, and of the upload.
python_versions() {
    (cd "$1" && for file in ci.yml release.yml; do
        sed -n 's/^        python: \[\(.*\)\]$/\1/p' "$file" | tr -d '" '
    done
    sed -n "s/^        if: matrix\.python == '\(.*\)'\$/\1/p" release.yml)
}
# python_fault DIR: what does not match in the workflows of DIR.
python_fault() {
    local versions
    mapfile -t versions < <(python_versions "$1")
    if [ "${#versions[@]}" -ne 3 ]; then
        echo "found ${#versions[@]} of 3 version lines"
    elif [ "${versions[0]}" != "${versions[1]}" ]; then
        echo "ci.yml has ${versions[0]}, release.yml has ${versions[1]}"
    elif [ "${versions[1]##*,}" != "${versions[2]}" ]; then
        echo "release.yml uploads ${versions[2]}, but its newest is ${versions[1]##*,}"
    fi
}
check "the Python versions of the workflows match" "" "$(python_fault "$workflows")"
# with_python FILE...: the fault once the matrix of each workflow FILE has 3.99 as its newest.
with_python() {
    rm -rf "$tmp/workflows"
    cp -R "$workflows" "$tmp/workflows"
    for file in "$@"; do
        sed -i 's/^\(        python: \["3.9", \)".*"\]$/\1"3.99"]/' "$tmp/workflows/$file"
    done
    python_fault "$tmp/workflows"
}
check "a new Python in one workflow only is a fault" "ci.yml has 3.9,3.99, release.yml has 3.9,3.15" \
    "$(with_python ci.yml)"
check "a new Python without its upload is a fault" "release.yml uploads 3.15, but its newest is 3.99" \
    "$(with_python ci.yml release.yml)"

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
check "the wrong processor is refused" \
    "check-runner: this job needs linux/amd64, but the runner is Linux ARM64.
exit 1" "$(runner Linux ARM64 linux arm64 -- linux amd64)"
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

# --- vsix.sh: only a release tag gives the extension a version.
for tag in 1.2.3 v1.2 v1.2.3-rc1 ""; do
    check "vsix.sh refuses the tag '$tag'" \
        "vsix: '$tag' is not a release tag; use vX.Y.Z.
exit 1" "$(bash "$here/vsix.sh" "$tag" 2>&1 || echo "exit $?")"
done

[ "$fails" -eq 0 ] || { echo "platforms-test: $fails case(s) failed." >&2; exit 1; }
