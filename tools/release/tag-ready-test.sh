#!/bin/bash
# Offline checks for tag-ready.sh: each precondition refusal, then a passing
# and a failing CI run from a stubbed gh. Each case runs in a throwaway repo
# whose `origin` and `mirror` are local bare repos, so none reaches the network
# or GitHub. Usage: make check-scripts.
set -euo pipefail
# Under a Git hook, GIT_DIR, GIT_INDEX_FILE and friends point at the real
# repo; clear them so the fixture's git calls stay in the fixture.
mapfile -t git_vars < <(git rev-parse --local-env-vars)
unset "${git_vars[@]}"
script="$(cd "$(dirname "$0")" && pwd)/tag-ready.sh"
work="$(mktemp -d)"
stub="$(mktemp -d)"
trap 'rm -rf "$work" "$stub"' EXIT
# A `gh` that refuses every call: a case that gets past the preconditions
# stops at the dispatch instead of reaching GitHub.
printf '#!/bin/sh\necho "gh stub: offline" >&2\nexit 1\n' >"$stub/gh"
chmod +x "$stub/gh"
export PATH="$stub:$PATH"
fails=0

# fixture builds a fresh repo on master, pushed to both remotes.
fixture() {
    rm -rf "${work:?}"/*
    git init --quiet --bare "$work/origin.git"
    git init --quiet --bare "$work/mirror.git"
    git init --quiet -b master "$work/repo"
    cd "$work/repo"
    git config user.email t@example.invalid
    git config user.name t
    git config core.hooksPath /dev/null
    echo a >file
    git add file
    git commit --quiet -m one
    git remote add origin "$work/origin.git"
    git remote add mirror "$work/mirror.git"
    git push --quiet origin master
    git push --quiet mirror master
}

# expect_refusal NAME WANT: run the script, require a non-zero exit and WANT
# in its stderr.
expect_refusal() {
    local name="$1" want="$2" err status=0
    err="$(bash "$script" 2>&1 >/dev/null)" || status=$?
    if [ "$status" -eq 0 ] || [[ "$err" != *"$want"* ]]; then
        echo "FAIL $name: exit $status, stderr: $err" >&2
        fails=$((fails + 1))
    else
        echo "ok   $name"
    fi
}

fixture
git checkout --quiet -b feature
expect_refusal "off master" "run this on master"

fixture
echo b >file
expect_refusal "dirty tree" "working tree is not clean"

fixture
echo new >untracked
expect_refusal "untracked file" "working tree is not clean"

fixture
git commit --quiet --allow-empty -m unpushed
expect_refusal "master ahead of origin" "master does not match origin/master"

# Behind only after a fetch: another clone advances origin, and the local
# remote-tracking ref is stale until the script fetches.
fixture
git clone --quiet "$work/origin.git" "$work/other"
git -C "$work/other" -c user.email=t@example.invalid -c user.name=t \
    commit --quiet --allow-empty -m elsewhere
git -C "$work/other" push --quiet origin master
expect_refusal "master behind origin after fetch" "master does not match origin/master"

fixture
git remote remove mirror
expect_refusal "no mirror remote" "no 'mirror' remote"

# The mirror's master holds a commit HEAD lacks: pushing would need --force.
fixture
git clone --quiet "$work/mirror.git" "$work/other"
git -C "$work/other" -c user.email=t@example.invalid -c user.name=t \
    commit --quiet --allow-empty -m mirror-only
git -C "$work/other" push --quiet origin master
expect_refusal "mirror diverged" "mirror's master is not an ancestor of HEAD"

# The mirror's master is behind HEAD: the script fast-forwards it, then
# stops at the stubbed dispatch.
fixture
git commit --quiet --allow-empty -m two
git push --quiet origin master
expect_refusal "mirror behind, stops at dispatch" "gh stub: offline"
if [ "$(git -C "$work/mirror.git" rev-parse master)" = "$(git rev-parse HEAD)" ]; then
    echo "ok   mirror behind is fast-forwarded"
else
    echo "FAIL mirror behind is fast-forwarded: mirror master not at HEAD" >&2
    fails=$((fails + 1))
fi

# From here `gh` answers: run 41 is an older run of the commit, and run 42
# appears once ci.yml is dispatched. `gh run watch --exit-status` exits
# non-zero when any job of the run failed, which WATCH_STATUS stands for.
cat >"$stub/gh" <<'STUB'
#!/bin/sh
case "$1 $2" in
"run list")
    [ ! -f "$STUB_STATE" ] || echo 42
    echo 41
    ;;
"workflow run") echo "$*" >"$STUB_STATE" ;;
"run watch")
    [ "$3" = 42 ] || { echo "gh stub: watched run $3" >&2; exit 9; }
    case "$*" in *--exit-status*) exit "$WATCH_STATUS" ;; esac
    ;;
*) echo "gh stub: unexpected: $*" >&2; exit 9 ;;
esac
STUB
export STUB_STATE="$work/dispatched" WATCH_STATUS=1

fixture
expect_refusal "a platform fails" "CI failed. Details: gh run view 42"

fixture
WATCH_STATUS=0
name="every platform passes"
want="tag-ready: CI green on all four platforms, on master @ $(git rev-parse --short=7 HEAD)."
if out="$(bash "$script" 2>&1)" && [[ "$out" == *"$want"* && "$out" == *"CI run 42"* ]] &&
    [[ "$(cat "$STUB_STATE")" == "workflow run ci.yml "*" --ref master" ]]; then
    echo "ok   $name"
else
    echo "FAIL $name: $out" >&2
    fails=$((fails + 1))
fi

[ "$fails" -eq 0 ] || { echo "tag-ready-test: $fails case(s) failed." >&2; exit 1; }
