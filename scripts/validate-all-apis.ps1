// 验证脚本: 全链路 API 联通性 + 数据完整性
// 检查项目、工序、合同、生产、采购、协同、审计日志、快照服务等关键模块
$BASE = "http://localhost:15055/api/v1"
$results = @()

function Test-Endpoint {
    param([string]$Name, [string]$Path, [string]$Method = "GET", [hashtable]$Headers = @{}, [string]$Body = $null)
    $url = "$BASE$Path"
    $headersPlain = @{}
    foreach ($key in $Headers.Keys) { $headersPlain[$key] = $Headers[$key] }
    try {
        if ($Method -eq "GET") {
            $resp = Invoke-RestMethod -Uri $url -Method Get -Headers $headersPlain -TimeoutSec 8
        } else {
            $resp = Invoke-RestMethod -Uri $url -Method $Method -Headers $headersPlain -Body $Body -ContentType "application/json" -TimeoutSec 8
        }
        $count = $null
        if ($resp.data) {
            if ($resp.data.items) { $count = $resp.data.items.Count } elseif ($resp.data.total) { $count = $resp.data.total } elseif ($resp.data.count -ne $null) { $count = $resp.data.count }
        }
        return [pscustomobject]@{
            Module   = $Name
            Path     = $Path
            Method   = $Method
            Status   = "OK"
            Code     = $resp.code
            Count    = $count
        }
    } catch {
        $code = $null
        if ($_.Exception.Response) { $code = [int]$_.Exception.Response.StatusCode }
        return [pscustomobject]@{
            Module   = $Name
            Path     = $Path
            Method   = $Method
            Status   = "FAIL"
            Code     = $code
            Error    = $_.Exception.Message.Substring(0, [Math]::Min(80, $_.Exception.Message.Length))
        }
    }
}

# 1. 基础健康
$results += Test-Endpoint -Name "健康检查" -Path "/health"
$results += Test-Endpoint -Name "健康检查DB" -Path "/health/db"

# 2. 认证相关
$loginBody = '{"username":"admin","password":"admin123"}'
try {
    $loginResp = Invoke-RestMethod -Uri "$BASE/auth/login" -Method Post -Body $loginBody -ContentType "application/json" -TimeoutSec 8
    $token = $loginResp.data.token
    Write-Host "[登录成功] token = $($token.Substring(0,20))..." -ForegroundColor Green
} catch {
    Write-Host "[登录失败] $($_.Exception.Message)" -ForegroundColor Red
    $token = $null
}

if ($token) {
    $authHeader = @{ "Authorization" = "Bearer $token" }

    # 3. 业务核心数据
    $results += Test-Endpoint -Name "项目列表" -Path "/projects?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "客户列表" -Path "/customers?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "供应商列表" -Path "/suppliers?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "物料列表" -Path "/materials?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "合同列表" -Path "/contracts?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "生产工单" -Path "/production-orders?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "采购订单" -Path "/purchase-orders?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "销售订单" -Path "/sales-orders?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "BOM列表" -Path "/boms?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "发货单" -Path "/shipments?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "发票" -Path "/invoices?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "库存" -Path "/inventory?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "质量检验" -Path "/quality-inspections?page=1&page_size=5" -Headers $authHeader

    # 4. 协同支撑
    $results += Test-Endpoint -Name "工序库" -Path "/processes?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "工作流" -Path "/workflows?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "工作流统计" -Path "/workflows/stats/summary" -Headers $authHeader
    $results += Test-Endpoint -Name "通知" -Path "/notifications?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "文件" -Path "/files?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "报告" -Path "/reports?page=1&page_size=5" -Headers $authHeader

    # 5. 审计日志 + 快照
    $results += Test-Endpoint -Name "审计日志列表" -Path "/audit-logs?page=1&page_size=5" -Headers $authHeader
    $results += Test-Endpoint -Name "审计日志统计" -Path "/audit-logs/stats" -Headers $authHeader
    $results += Test-Endpoint -Name "快照列表" -Path "/audit-logs/snapshots?resource_type=project" -Headers $authHeader

    # 6. BOM Guard 安全
    $results += Test-Endpoint -Name "BOM Guard操作日志" -Path "/bom-guard/operations/logs?page=1&page_size=5" -Headers $authHeader

    # 7. 系统设置
    $results += Test-Endpoint -Name "当前用户" -Path "/users/me" -Headers $authHeader
    $results += Test-Endpoint -Name "系统参数" -Path "/system/params" -Headers $authHeader
    $results += Test-Endpoint -Name "角色列表" -Path "/roles" -Headers $authHeader
    $results += Test-Endpoint -Name "权限列表" -Path "/permissions" -Headers $authHeader
}

# 输出
$results | Format-Table -AutoSize Module, Method, Path, Status, Code, Count

$okCount = ($results | Where-Object { $_.Status -eq "OK" }).Count
$failCount = ($results | Where-Object { $_.Status -eq "FAIL" }).Count
$totalCount = $results.Count
Write-Host "`n========== 验证结果汇总 ==========" -ForegroundColor Cyan
Write-Host "总测试端点: $totalCount" -ForegroundColor White
Write-Host "成功: $okCount" -ForegroundColor Green
Write-Host "失败: $failCount" -ForegroundColor Red
if ($failCount -gt 0) {
    Write-Host "`n失败详情:" -ForegroundColor Red
    $results | Where-Object { $_.Status -eq "FAIL" } | Format-Table -AutoSize Module, Path, Code, Error
}
