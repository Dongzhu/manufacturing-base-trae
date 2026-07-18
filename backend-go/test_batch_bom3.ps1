$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }

$projectId = "a0000001-0000-0000-0000-000000000001"
$bomNo = "BOM-E2E-" + [DateTimeOffset]::Now.ToUnixTimeSeconds()
$body4 = @{ bom_no = $bomNo; version = "1.0"; remark = "E2E v4.3" } | ConvertTo-Json
$r4 = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId" -Headers $auth -Method POST -ContentType "application/json" -Body $body4 -UseBasicParsing -TimeoutSec 10
$projectBOMId = $r4.data.id
Write-Host "projectBOMId=$projectBOMId"

$r5 = Invoke-RestMethod -Uri "$base/projects/batches" -Headers $auth -Method GET -UseBasicParsing -TimeoutSec 10
$batchId = $r5.data.items[0].id
Write-Host "batchId=$batchId"

$batchBomNo = $bomNo + "-B01"
$body5 = @{ parent_bom_id = $projectBOMId; bom_no = $batchBomNo; version = "1.0"; remark = "v4.3 decompose" } | ConvertTo-Json
Write-Host "body5=$body5"
try {
    $r5a = Invoke-WebRequest -Uri "$base/bom-scope/batch/$batchId" -Headers $auth -Method POST -ContentType "application/json" -Body $body5 -UseBasicParsing -TimeoutSec 10
    Write-Host "Status: $($r5a.StatusCode)"
    Write-Host "Content: $($r5a.Content)"
} catch {
    Write-Host "ERROR: $($_.Exception.Message)"
    $resp = $_.Exception.Response
    if ($resp) {
        $s = $resp.GetResponseStream()
        $rd = New-Object System.IO.StreamReader($s)
        Write-Host "BODY: $($rd.ReadToEnd())"
    }
}
