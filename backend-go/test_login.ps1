$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

Write-Host "=== Try admin/admin123 ==="
try {
    $r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
    Write-Host "OK: token_len=$($r1.data.token.Length)"
} catch {
    Write-Host "FAIL: $($_.Exception.Message)"
    $r = $_.Exception.Response
    if ($r) {
        $s = $r.GetResponseStream()
        $rd = New-Object System.IO.StreamReader($s)
        Write-Host "BODY: $($rd.ReadToEnd())"
    }
}

Write-Host "=== Try admin/123456 ==="
try {
    $r2 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"123456"}' -UseBasicParsing -TimeoutSec 10
    Write-Host "OK: token_len=$($r2.data.token.Length)"
} catch {
    Write-Host "FAIL: $($_.Exception.Message)"
    $r = $_.Exception.Response
    if ($r) {
        $s = $r.GetResponseStream()
        $rd = New-Object System.IO.StreamReader($s)
        Write-Host "BODY: $($rd.ReadToEnd())"
    }
}
