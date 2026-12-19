param([switch]$Quick)
$ErrorActionPreference = "Stop"
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
function Assert-Ok([string]$name) { if ($LASTEXITCODE -ne 0) { throw "$name failed with exit $LASTEXITCODE" } }
Write-Host "[check] validate"
python "$root/tooling/validator/validate.py" --root $root
Assert-Ok "validator"
Write-Host "[check] validator tests"
python -m unittest discover -s "$root/tooling/validator" -p "test_*.py"
Assert-Ok "validator tests"
Write-Host "[check] requirement consistency (consistency.py --write to regenerate)"
python "$root/tooling/check/consistency.py"
Assert-Ok "requirement consistency"
if (-not $Quick) {
  Write-Host "[check] go test/build"
  Push-Location "$root/core"
  try {
    go test ./...
    Assert-Ok "go test"
    go build -o "$root/bin/ops-platform.exe" ./cmd/ops-platform
    Assert-Ok "go build"
  } finally { Pop-Location }
  Write-Host "[check] frontend build"
  Push-Location "$root/core/shell"
  try {
    npm run build
    Assert-Ok "npm build"
  } finally { Pop-Location }
}
Write-Host "[check] git diff --check"
git -C "$root/.." diff --check
Assert-Ok "git diff --check"
Write-Host "[check] ok"
