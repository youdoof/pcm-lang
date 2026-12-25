#!/bin/bash
# Build the wheel of the Pygments lexer as dist/pygments_pcm-X.Y.Z-py3-none-any.whl,
# stamped with TAG without its v. cmd/wheelcheck checks what it holds. Then it is
# installed into a new virtual environment, with the oldest Pygments it accepts,
# and has to pass the package's own tests there. The wheel reaches dist/ only
# after both. Everything else happens in a temporary folder, so no committed file
# changes.
# Usage: pygments-wheel.sh TAG [PYTHON]
set -euo pipefail
tag="${1:-}"
python="${2:-python3}"
if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "pygments-wheel: '$tag' is not a release tag; use vX.Y.Z." >&2
    exit 1
fi
version="${tag#v}"
cd "$(dirname "$0")/../.."
package=lexers/pygments
wheel="pygments_pcm-$version-py3-none-any.whl"
# A failure must not leave an older wheel that looks like the new one.
rm -f "dist/$wheel"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
export PYTHONDONTWRITEBYTECODE=1 PIP_DISABLE_PIP_VERSION_CHECK=1

# flit takes a licence only from the package's own folder.
mkdir "$stage/package"
cp -r LICENSE "$package/README.md" "$package/pyproject.toml" "$package/src" "$stage/package"
sed -i "s/^version = \"0\.0\.0\"\$/version = \"$version\"/" "$stage/package/pyproject.toml"

"$python" -m venv "$stage/build"
"$stage/build/bin/python" -m pip install --quiet --require-hashes --only-binary :all: \
    -r "$package/requirements-check.txt"
"$stage/build/bin/python" -m pip wheel --quiet --no-build-isolation --no-deps \
    --wheel-dir "$stage/wheel" "$stage/package"
go run ./cmd/wheelcheck --tag "$tag" "$stage"/wheel/*.whl

# --no-index: the wheel must need nothing but the Pygments installed before it.
grep '^Pygments==' "$package/requirements-check.txt" >"$stage/pygments.txt"
"$python" -m venv "$stage/clean"
clean="$stage/clean/bin/python"
"$clean" --version
"$clean" -m pip install --quiet --require-hashes --only-binary :all: -r "$stage/pygments.txt"
"$clean" -m pip install --quiet --no-index "$stage/wheel/$wheel"
"$clean" -m pip check
PYGMENTS_PCM_VERSION="$version" "$clean" -m unittest discover -s "$package/tests"

mkdir -p dist
cp "$stage/wheel/$wheel" dist
echo "pygments-wheel: dist/$wheel"
