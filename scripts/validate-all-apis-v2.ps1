# 验证脚本 v2: 全链路 API 联通性 + 数据完整性
$BASE = "http://localhost:15055/api/v1"
$results = @()

function Test-Endpoint {
    param([string]$Name, [string]$Path, [string]$Method = "GET", [hashtable]$Headers = @{})
    $url = "$BASE$Path"
    $headersPlain = @{}
    foreach ($key in $Headers.Keys) { $headersPlain[$key] = $Headers[$key] }
    try {
        if ($Method -eq "GET") {
            $resp = Invoke-RestMethod -Uri $url -Method Get -Headers $headersPlain -TimeoutSec 8
        } else {
            $resp = Invoke-RestMethod -Uri $url -Method $Method -Headers $headersPlain -TimeoutSec 8
        }
        $count = $null
        if ($resp.data) {
            if ($resp.data.items) { $count = $resp.data.items.Count }
            elseif ($resp.data.total) { $count = $resp.data.total }
            elseif ($resp.data.count -ne $null) { $count = $resp.data.count }
        }
        return [pscustomobject]@{
            Module = $Name; Path = $Path; Method = $Method; Status = "OK"; Code = $resp.code; Count = $count
        }
    } catch {
        $code = $null
        if ($_.Exception.Response) { $code = [int]$_.Exception.Response.StatusCode }
        return [pscustomobject]@{
            Module = $Name; Path = $Path; Method = $Method; Status = "FAIL"; Code = $code
            Error = $_.Exception.Message.Substring(0, [Math]::Min(80, $_.Exception.Message.Length))
        }
    }
}

# Build URL with parameters safely
function Url($path) { "$BASE$path" }

# 1. 健康
$results += Test-Endpoint -Name "health" -Path "/health"

# 2. 登录
$loginBody = '{"username":"admin","password":"admin123"}'
try {
    $loginResp = Invoke-RestMethod -Uri "$BASE/auth/login" -Method Post -Body $loginBody -ContentType "application/json" -TimeoutSec 8
    $token = $loginResp.data.token
    Write-Host "[OK Login] token prefix: $($token.Substring(0,20))" -ForegroundColor Green
} catch {
    Write-Host "[FAIL Login] $($_.Exception.Message)" -ForegroundColor Red
    $token = $null
}

if ($token) {
    $h = @{ "Authorization" = "Bearer $token" }

    # 3. 业务核心数据 - 注意 path 包含 & 需要放进单引号字符串
    $results += Test-Endpoint -Name "projects" -Path '/projects?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "customers" -Path '/customers?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "suppliers" -Path '/suppliers?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "materials" -Path '/materials?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "contracts" -Path '/contracts?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "production-orders" -Path '/production-orders?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "purchase-orders" -Path '/purchase-orders?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "sales-orders" -Path '/sales-orders?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "boms" -Path '/boms?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "shipments" -Path '/shipments?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "invoices" -Path '/invoices?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "inventory" -Path '/inventory?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "quality-inspections" -Path '/quality-inspections?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "products" -Path '/products?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "processes" -Path '/processes?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "batches" -Path '/batches?page=1&page_size=5' -Headers $h

    # 4. 协同支撑
    $results += Test-Endpoint -Name "workflows" -Path '/workflows?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "workflows-stats" -Path '/workflows/stats/summary' -Headers $h
    $results += Test-Endpoint -Name "notifications" -Path '/notifications?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "files" -Path '/files?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "reports" -Path '/reports?page=1&page_size=5' -Headers $h

    # 5. 审计 + 快照
    $results += Test-Endpoint -Name "audit-logs" -Path '/audit-logs?page=1&page_size=5' -Headers $h
    $results += Test-Endpoint -Name "audit-logs-stats" -Path '/audit-logs/stats' -Headers $h
    $results += Test-Endpoint -Name "audit-snapshots" -Path '/audit-logs/snapshots?resource_type=project' -Headers $h

    # 6. BOM Guard
    $results += Test-Endpoint -Name "bom-guard-ops" -Path '/bom-guard/operations/logs?page=1&page_size=5' -Headers $h

    # 7. 系统
    $results += Test-Endpoint -Name "users-me" -Path '/users/me' -Headers $h
    $results += Test-Endpoint -Name "system-params" -Path '/system/params' -Headers $h
    $results += Test-Endpoint -Name "roles" -Path '/roles' -Headers $h
    $results += Test-Endpoint -Name "permissions" -Path '/permissions' -Headers $h
    $results += Test-Endpoint -Name "dashboard-stats" -Path '/dashboard/stats' -Headers $h
    $results += Test-Endpoint -Name "bom-stats" -Path '/boms/stats/summary' -Headers $h
}

$results | Format-Table -AutoSize Module, Method, Path, Status, Code, Count

$ok = ($results | Where-Object { $_.Status -eq "OK" }).Count
$fail = ($results | Where-Object { $_.Status -eq "FAIL" }).Count
$total = $results.Count
Write-Host ""
Write-Host "===== Summary =====" -ForegroundColor Cyan
Write-Host "Total: $total  OK: $ok  FAIL: $fail" -ForegroundColor White
if ($fail -gt 0) {
    Write-Host ""
    Write-Host "Failed details:" -ForegroundColor Red
    $results | Where-Object { $_.Status -eq "FAIL" } | Format-Table -AutoSize Module, Path, Code, Error
}
