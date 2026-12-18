#!/bin/sh
# Build a self-contained offline bundle from built bin/ and frontend dist/.
set -eu

VERSION=${1:-0.1.0}
case "$VERSION" in
  ''|*[!0-9.]*) printf 'error: version must look like 0.1.0\n' >&2; exit 1 ;;
esac
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
WORKSPACE=$(CDPATH= cd -- "$ROOT/../.." && pwd)
DIST=${OPS_DEPLOY_OUT:-$WORKSPACE/outputs/output_project/deploy}
OUT=$DIST/ops-platform-$VERSION

die() { printf 'error: %s\n' "$*" >&2; exit 1; }

[ -x "$ROOT/bin/ops-platform" ] || die "missing bin/ops-platform; run make build first"
[ -f "$ROOT/core/shell/dist/index.html" ] || die "missing core/shell/dist; run make frontend first"
[ -f "$ROOT/conf/config.example.yaml" ] || die "missing conf/config.example.yaml"

rm -rf "$OUT"
mkdir -p "$DIST"
mkdir -p "$OUT/bin" "$OUT/web" "$OUT/conf" "$OUT/deploy" "$OUT/tree"
cp "$ROOT/bin/ops-platform" "$OUT/bin/ops-platform"
chmod 0755 "$OUT/bin/ops-platform"
cp -a "$ROOT/core/shell/dist/." "$OUT/web/"
cp "$ROOT/conf/config.example.yaml" "$OUT/conf/config.example.yaml"
cp "$ROOT/tooling/deploy/install.sh" "$OUT/deploy/install.sh"
cp "$ROOT/tooling/deploy/ops-platform.service" "$OUT/deploy/ops-platform.service"
cp "$ROOT/tooling/deploy/README.md" "$OUT/deploy/README.md"
chmod 0755 "$OUT/deploy/install.sh"

(
  cd "$ROOT"
  tar --exclude='./bin' --exclude='./data' --exclude='./dist' --exclude='./core/shell/node_modules' --exclude='./core/shell/dist' --exclude='*/__pycache__' -cf - .
) | (
  cd "$OUT/tree"
  tar -xf -
)

mkdir -p "$OUT/tree/bin" "$OUT/tree/data"
cp "$ROOT/bin/00_manifest.json" "$OUT/tree/bin/00_manifest.json"
cp "$ROOT/data/00_manifest.json" "$OUT/tree/data/00_manifest.json"

printf '%s\n' "$VERSION" > "$OUT/VERSION"
tar -czf "$DIST/ops-platform-$VERSION.tar.gz" -C "$DIST" "ops-platform-$VERSION"

printf 'bundle: %s\n' "$OUT"
printf 'archive: %s\n' "$DIST/ops-platform-$VERSION.tar.gz"
