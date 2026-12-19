#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
echo "[check] validate"
python "$root/tooling/validator/validate.py" --root "$root"
echo "[check] validator tests"
python -m unittest discover -s "$root/tooling/validator" -p "test_*.py"
echo "[check] requirement consistency (make index to regenerate)"
python "$root/tooling/check/consistency.py"
echo "[check] go test/build"
(cd "$root/core" && go test ./... && go build -o "$root/bin/ops-platform" ./cmd/ops-platform)
echo "[check] frontend build"
(cd "$root/core/shell" && npm run build)
echo "[check] git diff --check"
git -C "$root/../.." diff --check
echo "[check] ok"
