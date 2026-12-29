#!/bin/bash
# Print the path of one pinned linter. The first run downloads the official
# program, checks its checksum and keeps it in .bin/, which Git ignores. To
# change a version, take the new checksum from the asset list of the official
# release on GitHub.
# Usage: tool.sh staticcheck|shellcheck|ruff|biome
set -euo pipefail

if [ "$(uname -s)-$(uname -m)" != Linux-x86_64 ]; then
    echo "tool.sh: only the linters for Linux amd64 are pinned." >&2
    exit 1
fi

# member is the program's path inside the archive, empty for a bare program.
tool="${1:-}"
case "$tool" in
staticcheck)
    version=2026.2.2
    sha256=14c081e0f0d05b5a4d4c53fd3d357d4a5af9d20501465fefc9024ee828d3aa5c
    url="https://github.com/dominikh/go-tools/releases/download/$version/staticcheck_linux_amd64.tar.gz"
    member=staticcheck/staticcheck
    ;;
shellcheck)
    version=0.12.0
    sha256=28827970d4166f58329182a0593f506ea54b40e34f18414ff43392baff9dc754
    url="https://github.com/koalaman/shellcheck/releases/download/v$version/shellcheck-v$version.linux.x86_64.tar.xz"
    member="shellcheck-v$version/shellcheck"
    ;;
ruff)
    version=0.17.8
    sha256=eb8f0373b712c82e328f85665d1db98ca3442c7e3a7bf6ba64bc9cbaaf94d5d5
    url="https://github.com/astral-sh/ruff/releases/download/$version/ruff-x86_64-unknown-linux-gnu.tar.gz"
    member=ruff-x86_64-unknown-linux-gnu/ruff
    ;;
biome)
    version=2.6.12
    sha256=d28f1c467655b1e1dd0a90e3459d6f954c50a9e9f463838042fd82ddb2dee400
    url="https://github.com/biomejs/biome/releases/download/%40biomejs%2Fbiome%40$version/biome-linux-x64"
    member=
    ;;
*)
    echo "tool.sh: no linter '$tool'; use staticcheck, shellcheck, ruff or biome." >&2
    exit 1
    ;;
esac

dir="$(cd "$(dirname "$0")" && pwd)/.bin/$tool-$version"
if [ ! -x "$dir/$tool" ]; then
    mkdir -p "$dir"
    tmp="$(mktemp -d "$dir/tmp.XXXXXX")"
    trap 'rm -rf "$tmp"' EXIT
    curl -fsSL --retry 3 -o "$tmp/download" "$url"
    if ! echo "$sha256  $tmp/download" | sha256sum --check --status; then
        echo "tool.sh: the checksum of $url is wrong; nothing was installed." >&2
        exit 1
    fi
    if [ -n "$member" ]; then
        tar -xf "$tmp/download" -C "$tmp" "$member"
    else
        member=download
        chmod +x "$tmp/download"
    fi
    mv "$tmp/$member" "$dir/$tool"
fi
echo "$dir/$tool"
