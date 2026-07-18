$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

# Login
$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }

# Get a project
$projectId = "a0000001-0000-0000-0000-000000000001"
Write-Host "projectId=$projectId"

# Create project BOM
$body = @{ bom_no = "BOM-DBG-1"; version = "1.0"; remark = "DBG" } | ConvertTo-Json
Write-Host "`n=== POST /bom-scope/project/$projectId ==="
try {
    $r4 = Invoke-WebRequest -Uri "$base/bom-scope/project/$projectId" -Headers $auth -Method POST -ContentType "application/json" -Body $body -UseBasicParsing -TimeoutSec 10
    Write-Host "Status: $($r4.StatusCode)"
    Write-Host "Content: $($r4.Content)"
} catch {
    Write-Host "ERROR: $($_.Exception.Message)"
    $resp = $_.Exception.Response
    if ($resp) {
        $s = $resp.GetResponseStream()
        $rd = New-Object System.IO.StreamReader($s)
        Write-Host "BODY: $($rd.ReadToEnd())"
    }
}
