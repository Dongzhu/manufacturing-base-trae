$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token

$projectId = "a0000001-0000-0000-0000-000000000001"
$body = '{"bom_no":"BOM-DBG-1","version":"1.0","remark":"DBG"}'

# Use curl to get raw response with body
$headers = @("Authorization: Bearer $token", "Content-Type: application/json")
$response = curl.exe -sS -X POST -H "Authorization: Bearer $token" -H "Content-Type: application/json" -d $body "$base/bom-scope/project/$projectId" -w "`nHTTP_CODE: %{http_code}`n"
Write-Host $response
