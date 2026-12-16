#!/bin/bash
# Run CI on the exact master commit about to be tagged: push it to the private
# `mirror` remote if needed, dispatch ci.yml there (its push trigger ignores
# master), and watch the run. Never tags and never pushes a tag.
# Usage: make tag-ready (on a clean master that matches origin/master).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

refuse() {
    echo "tag-ready: $*" >&2
    exit 1
}

branch="$(git symbolic-ref --short HEAD)"
[ "$branch" = "master" ] || refuse "run this on master, not '$branch'."
[ -z "$(git status --porcelain)" ] || refuse "working tree is not clean; commit or remove changes first."
git fetch --quiet origin master
sha="$(git rev-parse HEAD)"
[ "$sha" = "$(git rev-parse origin/master)" ] ||
    refuse "master does not match origin/master; push or pull first."

url="$(git remote get-url mirror 2>/dev/null)" || {
    echo "tag-ready: no 'mirror' remote. Add the private CI mirror first:" >&2
    echo "  git remote add mirror <url>" >&2
    exit 1
}
repo="${url#*github.com[:/]}"
repo="${repo%.git}"

# Bring the mirror's master up to HEAD, fast-forward only: a mirror master
# that holds commits HEAD lacks means something is off, so stop rather than
# force over it.
mirrored="$(git ls-remote mirror refs/heads/master | cut -f1)"
if [ "$mirrored" != "$sha" ]; then
    if [ -n "$mirrored" ]; then
        git fetch --quiet mirror master
        git merge-base --is-ancestor "$mirrored" "$sha" ||
            refuse "the mirror's master is not an ancestor of HEAD; inspect it before forcing."
    fi
    git push --quiet mirror "$sha:refs/heads/master"
fi

# ci.yml ignores pushes to master, so dispatch it. Note the runs that already
# exist for this commit first: a new one is the dispatched run, not an earlier
# tag-ready attempt.
list_runs() {
    gh run list --repo "$repo" --workflow ci.yml --event workflow_dispatch \
        --commit "$sha" --limit 20 --json databaseId --jq '.[].databaseId'
}
before="$(list_runs 2>/dev/null || true)"
gh workflow run ci.yml --repo "$repo" --ref master >/dev/null

# The run takes a few seconds to register after the dispatch, and the lookup
# can fail in that window, so keep polling through errors.
run=""
for _ in $(seq 1 30); do
    for id in $(list_runs 2>/dev/null || true); do
        if ! grep -qx "$id" <<<"$before"; then
            run="$id"
            break
        fi
    done
    [ -n "$run" ] && break
    sleep 2
done
[ -n "$run" ] || refuse "no dispatched CI run for $sha on $repo after 60s."

echo "tag-ready: watching $repo run $run for master @ ${sha:0:7}"
gh run watch "$run" --repo "$repo" --exit-status --interval 10 >/dev/null ||
    refuse "CI failed. Details: gh run view $run --repo $repo --log-failed"

cat <<MSG
tag-ready: CI green on master @ ${sha:0:7}. For the release record:
  CI run $run (workflow_dispatch on $repo), commit $sha
Tag it once the go-ahead is given (this script never tags or pushes a tag):
  git tag -a vX.Y.Z -m "tag pcm-lint vX.Y.Z" $sha
MSG
