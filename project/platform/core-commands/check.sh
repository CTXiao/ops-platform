#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
echo "[check] validate"
python "$root/core-validator/validate.py" --root "$root"
echo "[check] validator tests"
python -m unittest discover -s "$root/core-validator" -p "test_*.py"
echo "[check] go test/build"
(cd "$root/core-backend" && go test ./... && go build -o ../bin/ops-platform ./cmd/ops-platform)
echo "[check] frontend build"
(cd "$root/core-frontend" && npm run build)
echo "[check] git diff --check"
git -C "$root/../.." diff --check
echo "[check] ok"
