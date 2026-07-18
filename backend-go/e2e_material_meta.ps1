# BOM Studio v4.2 - Material Meta APIs E2E
# 验证：分类 / 最近使用 / 收藏

$base = "http://localhost:15055/api/v1"
$logins = @{"username"="admin";"password"="admin123"}
$token = ""

Write-Host "=== 1. 登录获取token ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ($logins | ConvertTo-Json)
    $token = $r.data.token
    if (-not $token) { $token = $r.data.access_token }
    Write-Host "token: $($token.Substring(0,20))..." -ForegroundColor Green
} catch {
    Write-Host "登录失败: $_" -ForegroundColor Red
    exit 1
}

$hdr = @{ "Authorization" = "Bearer $token" }

Write-Host "`n=== 2. 物料分类聚合 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials/categories" -Headers $hdr
    Write-Host "状态: 200" -ForegroundColor Green
    Write-Host "分类数: $($r.data.total)" -ForegroundColor Green
    $r.data.items | Select-Object -First 5 | ForEach-Object { Write-Host "  - $($_.category): $($_.count)" }
} catch {
    Write-Host "分类查询失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 3. 取一条物料ID ===" -ForegroundColor Cyan
$mid = ""
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials?page=1&page_size=1" -Headers $hdr
    $mid = $r.data.items[0].id
    Write-Host "物料ID: $mid, 名称: $($r.data.items[0].name)" -ForegroundColor Green
} catch {
    Write-Host "物料列表失败: $_" -ForegroundColor Red
    exit 1
}

Write-Host "`n=== 4. 记录最近使用 ===" -ForegroundColor Cyan
try {
    $body = @{ "material_id" = $mid } | ConvertTo-Json
    $r = Invoke-RestMethod -Method Post -Uri "$base/purchase/materials/recents" -Headers $hdr -ContentType "application/json" -Body $body
    Write-Host "状态: $($r.code), msg: $($r.message)" -ForegroundColor Green
} catch {
    Write-Host "记录最近使用失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 5. 查询最近使用 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials/recents?limit=5" -Headers $hdr
    Write-Host "总数: $($r.data.total)" -ForegroundColor Green
    $r.data.items | ForEach-Object { Write-Host "  - $($_.code) / $($_.name)" }
} catch {
    Write-Host "查询最近使用失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 6. 添加收藏 ===" -ForegroundColor Cyan
try {
    $body = @{ "material_id" = $mid } | ConvertTo-Json
    $r = Invoke-RestMethod -Method Post -Uri "$base/purchase/materials/favorites" -Headers $hdr -ContentType "application/json" -Body $body
    Write-Host "状态: $($r.code), msg: $($r.message)" -ForegroundColor Green
} catch {
    Write-Host "添加收藏失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 7. 重复添加收藏（幂等）===" -ForegroundColor Cyan
try {
    $body = @{ "material_id" = $mid } | ConvertTo-Json
    $r = Invoke-RestMethod -Method Post -Uri "$base/purchase/materials/favorites" -Headers $hdr -ContentType "application/json" -Body $body
    Write-Host "状态: $($r.code), msg: $($r.message)" -ForegroundColor Green
} catch {
    Write-Host "重复添加收藏失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 8. 查询收藏 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials/favorites" -Headers $hdr
    Write-Host "总数: $($r.data.total)" -ForegroundColor Green
    $r.data.items | ForEach-Object { Write-Host "  - $($_.code) / $($_.name)" }
} catch {
    Write-Host "查询收藏失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 9. 取消收藏 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Delete -Uri "$base/purchase/materials/favorites/$mid" -Headers $hdr
    Write-Host "状态: $($r.code), msg: $($r.message)" -ForegroundColor Green
} catch {
    Write-Host "取消收藏失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 10. 再次查询收藏（应为空）===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials/favorites" -Headers $hdr
    Write-Host "总数: $($r.data.total)" -ForegroundColor Green
} catch {
    Write-Host "查询失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 11. 验证：物料ID仍能查询 ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials/$mid" -Headers $hdr
    Write-Host "状态: $($r.code), 名称: $($r.data.name)" -ForegroundColor Green
} catch {
    Write-Host "查询失败: $_" -ForegroundColor Red
}

Write-Host "`n=== 完成 ===" -ForegroundColor Cyan
