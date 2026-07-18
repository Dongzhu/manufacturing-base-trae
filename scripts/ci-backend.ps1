# Start Go API for Playwright / CI on Windows (blocks until server exits)
$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root

if (-not (Test-Path .env)) {
  Copy-Item .env.example .env
}

$env:REDIS_ADDR = if ($env:REDIS_ADDR) { $env:REDIS_ADDR } else { '' }

$goBin = 'C:\Program Files\Go\bin'
if (Test-Path $goBin) {
  $env:Path = "$goBin;$env:Path"
}

if ($IsLinux -or $IsMacOS) {
  bash "$Root/scripts/ci-setup-db.sh"
} else {
  bash "$Root/scripts/ci-setup-db.sh"
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

Push-Location backend-go
try {
  Write-Host 'Starting Go server on :8088...'
  go run ./cmd/server
  exit $LASTEXITCODE
} finally {
  Pop-Location
}
