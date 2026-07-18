$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

# Login
$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }
Write-Host "token_len=$($token.Length)"

# Get a project
$r2 = Invoke-RestMethod -Uri "$base/bom-scope/projects/options" -Headers $auth -Method GET -UseBasicParsing -TimeoutSec 10
$projectId = $r2.data.items[0].id
Write-Host "projectId=$projectId"

# Direct test of tree endpoint
Write-Host "`n=== Test 1: tree endpoint with /project/$projectId/tree ==="
try {
    $r3 = Invoke-WebRequest -Uri "$base/bom-scope/project/$projectId/tree" -Headers $auth -UseBasicParsing -TimeoutSec 10
    Write-Host "Status: $($r3.StatusCode)"
    Write-Host "Content: $($r3.Content)"
} catch {
    Write-Host "ERROR: $($_.Exception.Message)"
    $resp = $_.Exception.Response
    if ($resp) {
        $s = $resp.GetResponseStream()
        $rd = New-Object System.IO.StreamReader($s)
        Write-Host "BODY: $($rd.ReadToEnd())"
    }
}
