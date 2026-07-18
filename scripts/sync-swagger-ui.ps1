param(
  [string]$Workspace = "d:\dev\manufacturing-base-trae",
  [string]$RepoUrl = "https://github.com/swagger-api/swagger-ui.git",
  [switch]$StrictRepo
)

$ErrorActionPreference = "Stop"

$thirdParty = Join-Path $Workspace "third-party"
$repoPath = Join-Path $thirdParty "swagger-ui"
$officialPath = Join-Path $thirdParty "swagger-ui-official"

if (-not (Test-Path $thirdParty)) {
  New-Item -ItemType Directory -Path $thirdParty | Out-Null
}

function Invoke-NativeChecked {
  param(
    [Parameter(Mandatory = $true)][string]$FilePath,
    [Parameter(Mandatory = $true)][string[]]$Arguments
  )

  & $FilePath @Arguments
  if ($LASTEXITCODE -ne 0) {
    throw "$FilePath exited with code $LASTEXITCODE"
  }
}

Write-Host "Sync official Swagger UI source repository..." -ForegroundColor Cyan
try {
  if (Test-Path $repoPath) {
    Invoke-NativeChecked -FilePath "git" -Arguments @("-C", $repoPath, "fetch", "--depth", "1", "origin")
    Invoke-NativeChecked -FilePath "git" -Arguments @("-C", $repoPath, "reset", "--hard", "origin/master")
  } else {
    Invoke-NativeChecked -FilePath "git" -Arguments @("clone", "--depth", "1", $RepoUrl, $repoPath)
  }
  Write-Host "Official source repository synced: $repoPath" -ForegroundColor Green
} catch {
  $message = "Official source repository sync failed: $($_.Exception.Message)"
  if ($StrictRepo) {
    throw $message
  }
  Write-Warning "$message; continue updating swagger-ui-dist package."
}

Write-Host "Install latest official swagger-ui-dist package..." -ForegroundColor Cyan
Invoke-NativeChecked -FilePath "npm" -Arguments @("install", "--prefix", $officialPath, "swagger-ui-dist@latest", "--no-audit", "--no-fund")

$packageJson = Join-Path $officialPath "node_modules/swagger-ui-dist/package.json"
if (Test-Path $packageJson) {
  $pkg = Get-Content $packageJson -Raw | ConvertFrom-Json
  Write-Host "Swagger UI fallback assets ready: swagger-ui-dist@$($pkg.version)" -ForegroundColor Green
  Write-Host "Runtime entry: /docs/swagger-official" -ForegroundColor Green
} else {
  throw "swagger-ui-dist/package.json not found; install failed"
}
