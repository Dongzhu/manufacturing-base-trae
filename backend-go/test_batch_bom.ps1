. $ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }

$projectId = "a0000001-0000-0000-0000-000000000001"
$projectBomNo = "BOM-DBG-P-" + [DateTimeOffset]::Now.ToUnixTimeSeconds()
$body = @{ bom_no = $projectBomNo; version = "1.0"; remark = "DBG" } | ConvertTo-Json
$r4 = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId" -Headers $auth -Method POST -ContentType "application/json" -Body $body -UseBasicParsing -TimeoutSec 10
$projectBOMId = $r4.data.id
Write-Host "projectBOMId=$projectBOMId"

$batches = Invoke-RestMethod -Uri "$base/projects/batches" -Headers $auth -Method GET -UseBasicParsing -TimeoutSec 10
$batchId = $batches.data.items[0].id
Write-Host "batchId=$batchId"

$body5 = @{ parent_bom_id = $projectBOMId; bom_no = ($projectBomNo + "-B01"); version = "1.0"; remark = "v4.3 decompose" } | ConvertTo-Json
Write-Host "body5=$body5"
try {
    $r5 = Invoke-WebRequest -Uri "$base/bom-scope/batch/$batchId" -Headers $auth -Method POST -ContentType "application/json" -Body $body5 -UseBasicParsing -TimeoutSec 10
    Write-Host "Status: $($r5.StatusCode)"
    Write-Host "Content: $($r5.Content)"
} catch {
    Write-Host "ERROR: $($_.Exception.Message)"
    $resp = $_.Exception.Response
    if ($resp) {
        $s = $resp.GetResponseStream()
        $rd = New-Object System.IO.StreamReader($s)
        Write-Host "BODY: $($rd.ReadToEnd())"
    }
}
