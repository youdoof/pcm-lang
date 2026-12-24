#!/bin/bash
# Print the platforms a workflow run builds and tests, as one line of JSON for
# a job matrix. ci.yml and release.yml take their platforms and runner labels
# from here.
#
# Usage: platforms.sh push|workflow_dispatch|all
#   push               the two platforms `make premerge` covers
#   workflow_dispatch  all six (`make tag-ready`)
#   all                all six, whatever the event (release.yml)
#
# `exe` is the file name suffix of a program. The labels are GitHub's standard
# runners, which private and public repositories can both use:
# https://docs.github.com/en/actions/reference/runners/github-hosted-runners
set -euo pipefail

premerge='{"goos":"linux","goarch":"amd64","runner":"ubuntu-latest","exe":""}
{"goos":"windows","goarch":"amd64","runner":"windows-latest","exe":".exe"}'
rest='{"goos":"linux","goarch":"arm64","runner":"ubuntu-24.04-arm","exe":""}
{"goos":"windows","goarch":"arm64","runner":"windows-11-arm","exe":".exe"}
{"goos":"darwin","goarch":"amd64","runner":"macos-26-intel","exe":""}
{"goos":"darwin","goarch":"arm64","runner":"macos-26","exe":""}'

case "${1:-}" in
push) list="$premerge" ;;
workflow_dispatch | all) list="$premerge"$'\n'"$rest" ;;
*)
    echo "platforms: no platforms for '${1:-}'; use push, workflow_dispatch or all." >&2
    exit 1
    ;;
esac
echo "[${list//$'\n'/,}]"
