$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

Write-Host "=== Get raw response ==="
$resp = Invoke-WebRequest -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
Write-Host "Status: $($resp.StatusCode)"
Write-Host "Content: $($resp.Content)"
