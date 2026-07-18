$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

# Login
$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }

# Get all projects
Write-Host "=== /api/v1/projects ==="
try {
    $r2 = Invoke-WebRequest -Uri "$base/projects" -Headers $auth -UseBasicParsing -TimeoutSec 10
    Write-Host "Status: $($r2.StatusCode)"
    Write-Host "Content: $($r2.Content.Substring(0, [Math]::Min(2000, $r2.Content.Length)))"
} catch {
    Write-Host "ERROR: $($_.Exception.Message)"
}
