#!/bin/bash
# Lint every language of the repository, and check the format of the ones gofmt
# does not cover. Each part runs even when another fails. Usage: make check-lint,
# or make fix-lint to write the safe fixes and the format.
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1
fails=0

# part NAME COMMAND...: run COMMAND and report how it went.
part() {
    local name="$1"
    shift
    if "$@"; then
        echo "ok   $name"
    else
        echo "FAIL $name. \`make fix-lint\` fixes what it safely can." >&2
        fails=1
    fi
}

staticcheck="$(tools/lint/tool.sh staticcheck)" &&
    shellcheck="$(tools/lint/tool.sh shellcheck)" &&
    ruff="$(tools/lint/tool.sh ruff)" &&
    biome="$(tools/lint/tool.sh biome)" || exit 1

mapfile -t scripts < <(git ls-files -co --exclude-standard -- '*.sh' .githooks)
if [ "${1:-}" = --fix ]; then
    "$ruff" check --quiet --fix lexers/pygments
    "$ruff" format --quiet lexers/pygments
    "$biome" check --colors=off --write >/dev/null 2>&1
fi
part "staticcheck (Go)" "$staticcheck" ./...
part "shellcheck (shell)" "$shellcheck" "${scripts[@]}"
part "ruff check (Python)" "$ruff" check --quiet lexers/pygments
part "ruff format (Python)" "$ruff" format --quiet --check lexers/pygments
part "biome (TypeScript, JavaScript, CSS)" "$biome" ci --colors=off --error-on-warnings
exit "$fails"
