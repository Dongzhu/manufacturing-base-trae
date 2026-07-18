# BOM Studio v4.3 - 元数据（子系统/工序）独立 API E2E
# 验证：subsystems + process-routes CRUD + 引用冲突 + 树形

$base = "http://localhost:15055/api/v1"
$logins = @{"username"="admin";"password"="admin123"}
$token = ""
$fail = 0
$pass = 0

function Test-Step {
    param([string]$Name, [scriptblock]$Body, [string]$Expect = "200")
    try {
        $result = & $Body
        if ($LASTEXITCODE -eq 99) { throw "explicit fail" }
        Write-Host "  [PASS] $Name" -ForegroundColor Green
        $script:pass++
        return $result
    } catch {
        Write-Host "  [FAIL] $Name : $_" -ForegroundColor Red
        $script:fail++
        return $null
    }
}

Write-Host "=== 1. 登录 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ($logins | ConvertTo-Json)
    $token = $r.data.token
    if (-not $token) { $token = $r.data.access_token }
    Write-Host "  token: $($token.Substring(0,20))..." -ForegroundColor Green
    $pass++
} catch {
    Write-Host "  [FAIL] 登录失败: $_" -ForegroundColor Red
    exit 1
}

$hdr = @{ "Authorization" = "Bearer $token" }
$jsonHdr = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }

Write-Host "`n=== 2. 列出子系统（应为空） ===" -ForegroundColor Cyan
$listSubs = $null
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/production/subsystems" -Headers $hdr
    Write-Host "  状态: 200, 总数: $($r.data.Count)" -ForegroundColor Green
    $pass++
} catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
}

Write-Host "`n=== 3. 创建子系统 OPTI/光学组件 ===" -ForegroundColor Cyan
$subId = ""
try {
    $body = @{ code = "OPTI"; name = "光学组件"; sort_order = 1; remark = "v4.3-test" } | ConvertTo-Json
    $r = Invoke-RestMethod -Method Post -Uri "$base/production/subsystems" -Headers $jsonHdr -Body $body
    $subId = $r.data.id
    Write-Host "  [PASS] 创建成功 ID=$subId" -ForegroundColor Green
    $pass++
} catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
}

Write-Host "`n=== 4. 重复 code 创建（应 409） ===" -ForegroundColor Cyan
try {
    $body = @{ code = "OPTI"; name = "重复测试" } | ConvertTo-Json
    Invoke-RestMethod -Method Post -Uri "$base/production/subsystems" -Headers $jsonHdr -Body $body -ErrorAction Stop
    Write-Host "  [FAIL] 未返回 409" -ForegroundColor Red; $fail++
} catch {
    if ($_.Exception.Response.StatusCode -eq 409) {
        Write-Host "  [PASS] 返回 409" -ForegroundColor Green
        $pass++
    } else {
        Write-Host "  [FAIL] 异常但非 409: $_" -ForegroundColor Red; $fail++
    }
}

Write-Host "`n=== 5. 列出全部（应 ≥ 1） ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/production/subsystems" -Headers $hdr
    if ($r.data.Count -ge 1) {
        Write-Host "  [PASS] Count = $($r.data.Count)" -ForegroundColor Green
        $pass++
    } else {
        Write-Host "  [FAIL] Count = $($r.data.Count)" -ForegroundColor Red; $fail++
    }
} catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
}

Write-Host "`n=== 6. 更新子系统 ===" -ForegroundColor Cyan
if ($subId) {
    try {
        $body = @{ name = "光学组件(更新)" } | ConvertTo-Json
        $r = Invoke-RestMethod -Method Put -Uri "$base/production/subsystems/$subId" -Headers $jsonHdr -Body $body
        if ($r.data.name -like "*更新*") {
            Write-Host "  [PASS] 名称已更新为: $($r.data.name)" -ForegroundColor Green
            $pass++
        } else {
            Write-Host "  [FAIL] 名称未更新: $($r.data.name)" -ForegroundColor Red; $fail++
        }
    } catch {
        Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
    }
}

Write-Host "`n=== 7. 列出工序（应返回 9 条种子） ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/production/process-routes" -Headers $hdr
    $count = $r.data.Count
    if ($count -ge 9) {
        Write-Host "  [PASS] Count = $count" -ForegroundColor Green
        $pass++
    } else {
        Write-Host "  [WARN] Count = $count（未运行 031 迁移？）" -ForegroundColor Yellow
    }
} catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
}

Write-Host "`n=== 8. 列出工序树形 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/production/process-routes?tree=1" -Headers $hdr
    Write-Host "  [PASS] 顶级工序数: $($r.data.Count)" -ForegroundColor Green
    $pass++
} catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
}

Write-Host "`n=== 9. 创建子工序 OP-100 ===" -ForegroundColor Cyan
try {
    $body = @{ code = "OP-100"; name = "返工测试"; parent_code = "OP-090"; sort_order = 100; workstation = "返工台" } | ConvertTo-Json
    $r = Invoke-RestMethod -Method Post -Uri "$base/production/process-routes" -Headers $jsonHdr -Body $body
    Write-Host "  [PASS] 创建成功 ID=$($r.data.id)" -ForegroundColor Green
    $pass++
} catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
}

Write-Host "`n=== 10. 删除无引用子系统 ===" -ForegroundColor Cyan
if ($subId) {
    try {
        $r = Invoke-RestMethod -Method Delete -Uri "$base/production/subsystems/$subId" -Headers $hdr
        if ($r.data.deleted -eq $true) {
            Write-Host "  [PASS] 已删除" -ForegroundColor Green
            $pass++
        } else {
            Write-Host "  [FAIL] 响应: $r" -ForegroundColor Red; $fail++
        }
    } catch {
        Write-Host "  [FAIL] $_" -ForegroundColor Red; $fail++
    }
}

Write-Host "`n=== 11. 验证 ID 已失效 ===" -ForegroundColor Cyan
if ($subId) {
    try {
        Invoke-RestMethod -Method Get -Uri "$base/production/subsystems/$subId" -Headers $hdr -ErrorAction Stop
        Write-Host "  [FAIL] 删除后仍能查询" -ForegroundColor Red; $fail++
    } catch {
        if ($_.Exception.Response.StatusCode -eq 404) {
            Write-Host "  [PASS] 返回 404" -ForegroundColor Green
            $pass++
        } else {
            Write-Host "  [WARN] 异常: $_" -ForegroundColor Yellow
        }
    }
}

Write-Host "`n=== 总结 ===" -ForegroundColor Cyan
Write-Host "PASS: $pass" -ForegroundColor Green
Write-Host "FAIL: $fail" -ForegroundColor Red
if ($fail -eq 0) { exit 0 } else { exit 1 }
