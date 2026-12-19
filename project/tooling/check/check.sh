#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
quick=0
case "${1:-}" in
  -q|--quick) quick=1 ;;
  "") ;;
  *) echo "usage: check.sh [-q|--quick]" >&2; exit 2 ;;
esac
echo "[check] validate"
python "$root/tooling/validator/validate.py" --root "$root"
echo "[check] validator tests"
python -m unittest discover -s "$root/tooling/validator" -p "test_*.py"
echo "[check] requirement consistency (consistency.py --write to regenerate)"
python "$root/tooling/check/consistency.py"
if [ "$quick" -eq 0 ]; then
  for tool in go npm; do
    if ! command -v "$tool" >/dev/null 2>&1; then
      echo "[check] $tool not on PATH; on Windows use project/tooling/check/check.ps1" >&2
      exit 2
    fi
  done
  echo "[check] go test/build"
  (cd "$root/core" && go test ./... && go build -o "$root/bin/ops-platform" ./cmd/ops-platform)
  echo "[check] frontend build"
  (cd "$root/core/shell" && npm run build)
fi
echo "[check] git diff --check"
git -C "$root/.." diff --check
echo "[check] ok"