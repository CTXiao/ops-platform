$ErrorActionPreference = "Stop"
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$root = Split-Path -Parent $PSScriptRoot
function Assert-Ok([string]$name) { if ($LASTEXITCODE -ne 0) { throw "$name failed with exit $LASTEXITCODE" } }
Write-Host "[check] validate"
python "$root/core-validator/validate.py" --root $root
Assert-Ok "validator"
Write-Host "[check] validator tests"
python -m unittest discover -s "$root/core-validator" -p "test_*.py"
Assert-Ok "validator tests"
Write-Host "[check] go test/build"
Push-Location "$root/core-backend"
try {
  go test ./...
  Assert-Ok "go test"
  go build -o ../bin/ops-platform.exe ./cmd/ops-platform
  Assert-Ok "go build"
} finally { Pop-Location }
Write-Host "[check] frontend build"
Push-Location "$root/core-frontend"
try {
  npm run build
  Assert-Ok "npm build"
} finally { Pop-Location }
Write-Host "[check] git diff --check"
git -C "$root/../.." diff --check
Assert-Ok "git diff --check"
Write-Host "[check] ok"
