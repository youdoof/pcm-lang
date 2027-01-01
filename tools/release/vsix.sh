#!/bin/bash
# Package the VS Code extension with the pcm-lint and the pcm-fmt of every
# release platform as dist/pcm-lang-X.Y.Z.vsix, then check the package. The
# programs are stamped with TAG and the extension with TAG without its v. The
# package is put together in a temporary folder, so no committed file changes.
# Usage: vsix.sh TAG
set -euo pipefail
tag="${1:-}"
if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "vsix: '$tag' is not a release tag; use vX.Y.Z." >&2
    exit 1
fi
version="${tag#v}"
cd "$(dirname "$0")/../.."
root="$PWD"
extension="$root/editors/vscode"
platforms="$(tools/release/platforms.sh all)"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

(cd "$extension" && npm ci --ignore-scripts --no-audit --no-fund && npm run build)

# Copy what vsce should see. cmd/vsixcheck below finds anything forgotten.
mkdir -p "$stage/images" "$stage/out"
cp "$root/LICENSE" "$extension/README.md" "$extension/CHANGELOG.md" "$extension/package.json" "$extension/language-configuration.json" "$stage"
cp "$extension/images/icon.png" "$stage/images"
cp -R "$extension/snippets" "$extension/syntaxes" "$stage"
cp -R "$extension/out/src" "$stage/out"

targets="$(node -e 'for (const p of JSON.parse(process.argv[1])) console.log(p.goos, p.goarch, p.exe)' "$platforms")"
while read -r goos goarch exe; do
    for tool in pcm-lint pcm-fmt; do
        tools/release/build.sh "$goos" "$goarch" "$tag" "$stage/bin/$goos-$goarch/$tool$exe" "$tool"
    done
done <<<"$targets"

# vsce makes the README's relative links absolute, but from the root of the
# repository. Point them at the extension's folder, at the same tag that
# editors/vscode/src/ links the guide at.
ref="$tag"
[ "$version" != 0.0.0 ] || ref=master
github=https://github.com/youdoof/pcm-lang
mkdir -p "$root/dist"
vsix="$root/dist/pcm-lang-$version.vsix"
rm -f "$vsix"
(cd "$stage" && "$extension/node_modules/.bin/vsce" package "$version" \
    --no-git-tag-version --no-update-package-json --no-dependencies \
    --baseContentUrl "$github/blob/$ref/editors/vscode" \
    --baseImagesUrl "$github/raw/$ref/editors/vscode" \
    --out "$vsix")
go run ./cmd/vsixcheck --platforms "$platforms" --extension "$extension" --tag "$tag" "$vsix"
