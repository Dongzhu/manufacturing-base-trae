$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token

Set-Content -Path "d:\dev\manufacturing-base-trae\backend-go\body.json" -Value '{"parent_bom_id":"e030d401-d005-4f6f-bf92-2a83311ea94e","bom_no":"BOM-E2E-1783550048-B01","version":"1.0","remark":"v4.3 decompose"}' -NoNewline

$response = curl.exe -sS -X POST -H "Authorization: Bearer $token" -H "Content-Type: application/json" --data-binary @d:/dev/manufacturing-base-trae/backend-go/body.json "$base/bom-scope/batch/b0000001-0000-0000-0000-000000000002" -w "`nHTTP_CODE: %{http_code}`n"
Write-Host $response
