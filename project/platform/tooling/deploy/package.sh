#!/bin/sh
# Build a self-contained offline bundle from built bin/ and frontend dist/.
set -eu

VERSION=${1:-0.1.0}
shift || true
case "$VERSION" in
  ''|*[!0-9.]*) printf 'error: version must look like 0.1.0\n' >&2; exit 1 ;;
esac
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
WORKSPACE=$(CDPATH= cd -- "$ROOT/../.." && pwd)
DIST=${OPS_DEPLOY_OUT:-$WORKSPACE/outputs/output_project/deploy}
OUT=$DIST/ops-platform-$VERSION
BINARY=${OPS_BINARY:-$ROOT/bin/ops-platform}

die() { printf 'error: %s\n' "$*" >&2; exit 1; }

while [ "$#" -gt 0 ]; do
  case "$1" in
    --binary)
      [ "$#" -ge 2 ] || die "--binary requires a value"
      BINARY=$2
      shift 2
      ;;
    *)
      die "unknown argument: $1"
      ;;
  esac
done

case "$BINARY" in
  /*) ;;
  *) BINARY=$(CDPATH= cd -- "$(dirname -- "$BINARY")" && pwd)/$(basename -- "$BINARY") ;;
esac
[ -f "$BINARY" ] || die "missing binary: $BINARY (run make build or pass --binary)"
[ -f "$ROOT/core/shell/dist/index.html" ] || die "missing core/shell/dist; run make frontend first"
[ -f "$ROOT/conf/config.example.yaml" ] || die "missing conf/config.example.yaml"

rm -rf "$OUT"
mkdir -p "$DIST"
mkdir -p "$OUT/bin" "$OUT/web" "$OUT/conf" "$OUT/deploy" "$OUT/platform"
cp "$BINARY" "$OUT/bin/ops-platform"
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
  cd "$OUT/platform"
  tar -xf -
)

mkdir -p "$OUT/platform/bin" "$OUT/platform/data"
cp "$ROOT/bin/00_manifest.json" "$OUT/platform/bin/00_manifest.json"
cp "$ROOT/data/00_manifest.json" "$OUT/platform/data/00_manifest.json"

printf '%s\n' "$VERSION" > "$OUT/VERSION"
tar -czf "$DIST/ops-platform-$VERSION.tar.gz" -C "$DIST" "ops-platform-$VERSION"

printf 'bundle: %s\n' "$OUT"
printf 'archive: %s\n' "$DIST/ops-platform-$VERSION.tar.gz"
