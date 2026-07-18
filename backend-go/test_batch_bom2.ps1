$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token

$projectId = "a0000001-0000-0000-0000-000000000001"
$projectBomNo = "BOM-DBG-P-" + [DateTimeOffset]::Now.ToUnixTimeSeconds()
$body = '{"bom_no":"' + $projectBomNo + '","version":"1.0","remark":"DBG"}'
$r4 = curl.exe -sS -X POST -H "Authorization: Bearer $token" -H "Content-Type: application/json" -d $body "$base/bom-scope/project/$projectId"
Write-Host "Create project BOM: $r4"
$projectBOMId = ($r4 | ConvertFrom-Json).data.id
Write-Host "projectBOMId=$projectBOMId"

$batches = curl.exe -sS -H "Authorization: Bearer $token" "$base/projects/batches"
Write-Host "Batches response: $batches"
$batchId = ($batches | ConvertFrom-Json).data.items[0].id
Write-Host "batchId=$batchId"

$body5 = '{"parent_bom_id":"' + $projectBOMId + '","bom_no":"' + ($projectBomNo + "-B01") + '","version":"1.0","remark":"v4.3 decompose"}'
Write-Host "body5=$body5"
$response = curl.exe -sS -X POST -H "Authorization: Bearer $token" -H "Content-Type: application/json" -d $body5 "$base/bom-scope/batch/$batchId" -w "`nHTTP_CODE: %{http_code}`n"
Write-Host "Batch create response: $response"
