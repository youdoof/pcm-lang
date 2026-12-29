# shellcheck shell=bash
# Shared by tools/premerge/premerge.sh and tools/release/tag-ready.sh, which
# both run ci.yml on the private `mirror` remote and watch the run. Source it
# after setting `name`, the prefix for the caller's messages.

# refuse MSG...: print MSG on stderr under the caller's name and exit 1.
refuse() {
    echo "${name:?}: $*" >&2
    exit 1
}

# mirror_repo: print the mirror's GitHub owner/repo. Without a `mirror` remote
# it prints how to add one and exits 1; call it as repo="$(mirror_repo)" under
# set -e so that exit stops the caller.
mirror_repo() {
    local url
    url="$(git remote get-url mirror 2>/dev/null)" || {
        echo "$name: no 'mirror' remote. Add the private CI mirror first:" >&2
        echo "  git remote add mirror <url>" >&2
        exit 1
    }
    url="${url#*github.com[:/]}"
    echo "${url%.git}"
}

# poll_run FIND: run the function FIND every 2s, up to 30 times, until it
# prints a run id, and print that id (empty after 60s). A run takes a few
# seconds to register, and the lookup can fail in that window (on a fresh
# mirror the workflow itself is not yet known), so polling goes on through
# errors.
poll_run() {
    local run=""
    for _ in $(seq 1 30); do
        run="$("$1" 2>/dev/null || true)"
        [ -n "$run" ] && break
        sleep 2
    done
    echo "$run"
}

# watch_run REPO RUN: wait for the run to finish; refuse if it failed.
watch_run() {
    gh run watch "$2" --repo "$1" --exit-status --interval 10 >/dev/null ||
        refuse "CI failed. Details: gh run view $2 --repo $1 --log-failed"
}
