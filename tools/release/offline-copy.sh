#!/bin/bash
# Build the offline copy of the docs site as dist/pcm-lang-docs-offline-X.Y.Z.zip,
# stamped with TAG without its v. The zip holds one folder of the same name. It is
# extracted again, into a path with a space, and tested there in a real Chrome or
# Chromium with no network. The zip reaches dist/ only after that. Set CHROME to
# the browser's program to pick one.
# Usage: offline-copy.sh TAG
set -euo pipefail
tag="${1:-}"
if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "offline-copy: '$tag' is not a release tag; use vX.Y.Z." >&2
    exit 1
fi
version="${tag#v}"
name="pcm-lang-docs-offline-$version"

browsers=(google-chrome google-chrome-stable chromium chromium-browser)
for program in "${browsers[@]}"; do
    CHROME="${CHROME:-$(command -v "$program" || true)}"
done
if ! command -v "$CHROME" >/dev/null; then
    echo "offline-copy: the check needs a browser, and found ${CHROME:-none of ${browsers[*]}}." >&2
    echo "Install Google Chrome or Chromium, such as with \`sudo apt install chromium\`, or set CHROME to its program." >&2
    exit 1
fi
CHROME="$(command -v "$CHROME")"
export CHROME

cd "$(dirname "$0")/../.."
# A failure must not leave an older zip that looks like the new one.
rm -f "dist/$name.zip"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

(cd site && npm ci --ignore-scripts --no-audit --no-fund && npm run build &&
    node offline/build.js "$version" "$stage/$name")
(cd "$stage" && python3 -m zipfile -c "$name.zip" "$name")

mkdir "$stage/a reader's folder"
python3 -m zipfile -e "$stage/$name.zip" "$stage/a reader's folder"
found="$(ls -A "$stage/a reader's folder")"
if [ "$found" != "$name" ]; then
    echo "offline-copy: the zip must hold the folder $name alone, and holds: $found" >&2
    exit 1
fi
(cd site && OFFLINE_COPY="$stage/a reader's folder/$name" OFFLINE_VERSION="$version" \
    node --test "offline/test/*.test.js")

mkdir -p dist
mv "$stage/$name.zip" dist
echo "offline-copy: dist/$name.zip"
