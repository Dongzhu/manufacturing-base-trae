$ErrorActionPreference = "Stop"

$base = "http://localhost:15055/api/v1"
$loginBody = '{"username":"admin","password":"admin123"}'
$r = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body $loginBody -UseBasicParsing -TimeoutSec 10
$token = $r.data.token
$auth = @{ Authorization = "Bearer $token" }

Write-Host "=== List Project Options ==="
$opts = Invoke-RestMethod -Uri "$base/bom-scope/projects/options" -Headers $auth -UseBasicParsing -TimeoutSec 10
$firstProj = $opts.data.items | Select-Object -First 1
Write-Host "First project: $($firstProj.code) $($firstProj.id)"

$projectId = $firstProj.id
Write-Host "`n=== Get Project BOM Tree (projectId=$projectId) ==="
try {
    $tree = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId/tree" -Headers $auth -UseBasicParsing -TimeoutSec 10
    Write-Host "Tree: roots=$($tree.data.roots.Count) total_boms=$($tree.data.total_boms)"
} catch {
    $err = $_.Exception.Message
    Write-Host "ERROR: $err"
    if ($_.Exception.Response) {
        $stream = $_.Exception.Response.GetResponseStream()
        $reader = New-Object System.IO.StreamReader($stream)
        $body = $reader.ReadToEnd()
        Write-Host "BODY: $body"
    }
}
