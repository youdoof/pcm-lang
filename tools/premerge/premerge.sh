#!/bin/bash
# Push the current branch to the private `mirror` remote and watch its CI run,
# so Windows-only failures show up before the merge, not on master.
# Usage: make premerge (from a feature branch).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

branch="$(git symbolic-ref --short HEAD)"
if [ "$branch" = "master" ]; then
    echo "premerge: run this on the feature branch, before merging it." >&2
    exit 1
fi
url="$(git remote get-url mirror 2>/dev/null)" || {
    echo "premerge: no 'mirror' remote. Add the private CI mirror first:" >&2
    echo "  git remote add mirror <url>" >&2
    exit 1
}
repo="${url#*github.com[:/]}"
repo="${repo%.git}"
sha="$(git rev-parse HEAD)"

git push --force --quiet mirror "HEAD:refs/heads/$branch"

# The run takes a few seconds to register after the push; the lookup can
# fail in that window (on a fresh mirror the workflow itself is not yet
# known), so keep polling through errors.
run=""
for _ in $(seq 1 30); do
    run="$(gh run list --repo "$repo" --workflow ci.yml --commit "$sha" --limit 1 \
        --json databaseId --jq '.[0].databaseId // empty' 2>/dev/null || true)"
    [ -n "$run" ] && break
    sleep 2
done
if [ -z "$run" ]; then
    echo "premerge: no CI run for $sha on $repo after 60s." >&2
    exit 1
fi
echo "premerge: watching $repo run $run for $branch @ ${sha:0:7}"
gh run watch "$run" --repo "$repo" --exit-status --interval 10 >/dev/null || {
    echo "premerge: CI failed. Details: gh run view $run --repo $repo --log-failed" >&2
    exit 1
}
echo "premerge: CI green on $branch @ ${sha:0:7}. Safe to merge."
