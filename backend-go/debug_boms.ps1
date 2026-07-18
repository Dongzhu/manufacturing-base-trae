$r = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -TimeoutSec 10
$token = $r.data.access_token
$h = @{ Authorization = "Bearer $token" }

# 获取产品列表
$products = (Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/products?page=1&page_size=20" -Headers $h).data.items
$firstProduct = $products[0]
$boms = (Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/products/$($firstProduct.id)/boms" -Headers $h).data.items

# 逐个测试 BOM 详情
foreach ($b in $boms) {
    try {
        $detail = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/boms/$($b.id)" -Headers $h -TimeoutSec 5
        $itemCount = if ($detail.data.items) { $detail.data.items.Count } else { 0 }
        Write-Host "  OK: id=$($b.id) items=$itemCount" -ForegroundColor Green
    } catch {
        $msg = $_.Exception.Message
        Write-Host "  FAIL: id=$($b.id) - $msg" -ForegroundColor Red
    }
}

# 同时检查 BOMS 主列表 API
Write-Host ""
Write-Host "=== Check BOM list API ===" -ForegroundColor Cyan
$boms2 = (Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/boms?page=1&page_size=20" -Headers $h).data.items
Write-Host "All BOMs:" $boms2.Count
foreach ($b in $boms2) {
    Write-Host "  BOM id=$($b.id) productId=$($b.product_id)"
}
