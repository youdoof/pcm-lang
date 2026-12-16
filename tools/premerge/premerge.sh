#!/bin/bash
# Push the current branch to the private `mirror` remote and watch its CI run,
# so Windows-only failures show up before the merge, not on master.
# Usage: make premerge (from a feature branch).
set -euo pipefail
name=premerge
source "$(cd "$(dirname "$0")" && pwd)/../lib/mirror-ci.sh"
cd "$(git rev-parse --show-toplevel)"

branch="$(git symbolic-ref --short HEAD)"
[ "$branch" != "master" ] || refuse "run this on the feature branch, before merging it."
repo="$(mirror_repo)"
sha="$(git rev-parse HEAD)"

git push --force --quiet mirror "HEAD:refs/heads/$branch"

find_run() {
    gh run list --repo "$repo" --workflow ci.yml --commit "$sha" --limit 1 \
        --json databaseId --jq '.[0].databaseId // empty'
}
run="$(poll_run find_run)"
[ -n "$run" ] || refuse "no CI run for $sha on $repo after 60s."

echo "premerge: watching $repo run $run for $branch @ ${sha:0:7}"
watch_run "$repo" "$run"
echo "premerge: CI green on $branch @ ${sha:0:7}. Safe to merge."
