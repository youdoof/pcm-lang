#!/bin/bash
# Print the path of the one Hugo version the site is built with. The first run
# downloads the official program, checks its checksum and keeps it in .hugo/,
# which Git ignores. To change the version, take the new checksum from
# hugo_<version>_checksums.txt of the official release.
set -euo pipefail
version=0.173.2
sha256=39c0e752107a8c38249cc44d5202c702b449a691619f977c4d011bec052c8d02 # linux-amd64

case "$(uname -s)-$(uname -m)" in
Linux-x86_64) ;;
*)
    echo "hugo.sh: only the Hugo for Linux amd64 is pinned." >&2
    exit 1
    ;;
esac

dir="$(cd "$(dirname "$0")" && pwd)/.hugo/$version"
if [ ! -x "$dir/hugo" ]; then
    mkdir -p "$dir"
    tmp="$(mktemp -d "$dir/tmp.XXXXXX")"
    trap 'rm -rf "$tmp"' EXIT
    archive="hugo_${version}_linux-amd64.tar.gz"
    curl -fsSL --retry 3 -o "$tmp/$archive" \
        "https://github.com/gohugoio/hugo/releases/download/v$version/$archive"
    if ! echo "$sha256  $tmp/$archive" | sha256sum --check --status; then
        echo "hugo.sh: the checksum of $archive is wrong; nothing was installed." >&2
        exit 1
    fi
    tar -xzf "$tmp/$archive" -C "$tmp" hugo
    mv "$tmp/hugo" "$dir/hugo"
fi
echo "$dir/hugo"
