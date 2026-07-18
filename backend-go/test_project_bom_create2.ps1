$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }

$projectId = "a0000001-0000-0000-0000-000000000001"
$bomNo = "BOM-E2E-" + [DateTimeOffset]::Now.ToUnixTimeSeconds()
$body4 = @{ bom_no = $bomNo; version = "1.0"; remark = "E2E v4.3" } | ConvertTo-Json
Write-Host "body=$body4"
try {
    $r4 = Invoke-WebRequest -Uri "$base/bom-scope/project/$projectId" -Headers $auth -Method POST -ContentType "application/json" -Body $body4 -UseBasicParsing -TimeoutSec 10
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
