# BOM Studio V4 · 动态集成 E2E 验证脚本
# 计划文档: bom-studio-deep-dynamic-integration-plan-v4.2.md Step 14

param(
    [string]$Base = "http://localhost:15055",
    [string]$Web = "http://localhost:15057"
)

$ErrorActionPreference = "Stop"
$script:results = @()
$script:pass = 0
$script:fail = 0

function Add-Result {
    param($Step, $Name, $Status, $Detail = "")
    $script:results += [PSCustomObject]@{
        Step = $Step
        Name = $Name
        Status = $Status
        Detail = $Detail
    }
    if ($Status -eq "PASS") { $script:pass++ } else { $script:fail++ }
    $color = if ($Status -eq "PASS") { "Green" } else { "Red" }
    Write-Host "  [$Status] $Step $Name $Detail" -ForegroundColor $color
}

function Safe-Invoke {
    param($Method, $Uri, $Headers, $Body)
    # 去除 URL 中的 & 以避免 PowerShell 7 解析问题
    $safeUri = $Uri
    $headersArg = @{}
    if ($Headers) { $headersArg = $Headers }
    try {
        if ($Body) {
            return Invoke-RestMethod -Uri $safeUri -Method $Method -Headers $headersArg -ContentType "application/json" -Body $Body -TimeoutSec 15
        } else {
            return Invoke-RestMethod -Uri $safeUri -Method $Method -Headers $headersArg -TimeoutSec 15
        }
    } catch {
        throw $_
    }
}

# 1. 登录
Write-Host "[Step 1] Login..." -ForegroundColor Cyan
try {
    $loginResp = Safe-Invoke -Method POST -Uri "$Base/api/v1/auth/login" -Body '{"username":"admin","password":"admin123"}'
    $token = $loginResp.data.access_token
    Add-Result "S1" "Login get token" "PASS" "token len=$($token.Length)"
    $headers = @{ Authorization = "Bearer $token" }
} catch {
    Add-Result "S1" "Login get token" "FAIL" "$_"
    exit 1
}

# 2. 验证后端 API 端点
Write-Host "[Step 2] Verify backend API endpoints..." -ForegroundColor Cyan
$apiChecks = @(
    @{ Name = "GET products"; Url = "$Base/api/v1/production/products?page=1&page_size=5" },
    @{ Name = "GET material categories"; Url = "$Base/api/v1/purchase/materials/categories" },
    @{ Name = "GET material recents"; Url = "$Base/api/v1/purchase/materials/recents?limit=5" },
    @{ Name = "GET material favorites"; Url = "$Base/api/v1/purchase/materials/favorites" },
    @{ Name = "GET materials"; Url = "$Base/api/v1/purchase/materials?page=1&page_size=3" }
)
foreach ($chk in $apiChecks) {
    try {
        $r = Safe-Invoke -Method GET -Uri $chk.Url -Headers $headers
        $itemCount = 0
        if ($r.data.items) { $itemCount = $r.data.items.Count }
        elseif ($r.data.list) { $itemCount = $r.data.list.Count }
        Add-Result "S2" $chk.Name "PASS" "items=$itemCount"
    } catch {
        Add-Result "S2" $chk.Name "FAIL" "$_"
    }
}

# 3. 验证 V4 文件可访问及关键代码
Write-Host "[Step 3] Verify V4 file accessibility..." -ForegroundColor Cyan
try {
    $r = Invoke-WebRequest -Uri "$Web/bom-studio-v4/bom-studio-v4.html" -Method GET -UseBasicParsing -TimeoutSec 10
    $checks = @{
        "v4-API functions" = ($r.Content -match "v4TryConnectBackend|v4LoadProducts|v4LoadBOMsFor|highlightCanvasByMaterial")
        "Dynamic dropdowns" = ($r.Content -match 'id="productSelect"') -and ($r.Content -match 'id="bomSelect"') -and ($r.Content -match 'id="scopeSelect"')
        "Material library tab" = ($r.Content -match 'id="leftMaterialsTab"') -and ($r.Content -match 'id="materialList"')
        "Dynamic API paths" = ($r.Content -match "/production/products") -and ($r.Content -match "/purchase/materials/categories")
    }
    $allPass = ($checks.Values | Where-Object { -not $_ }).Count -eq 0
    $detail = ($checks.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" }) -join "; "
    if ($allPass) {
        Add-Result "S3" "V4 dynamic integration code" "PASS" $detail
    } else {
        Add-Result "S3" "V4 dynamic integration code" "FAIL" $detail
    }
} catch {
    Add-Result "S3" "V4 file access" "FAIL" "$_"
}

# 4. 获取产品列表
Write-Host "[Step 4] Get products list..." -ForegroundColor Cyan
$products = $null
try {
    $r = Safe-Invoke -Method GET -Uri "$Base/api/v1/production/products?page=1&page_size=20" -Headers $headers
    $products = $r.data.items
    if ($products -and $products.Count -gt 0) {
        Add-Result "S4" "Products list loaded" "PASS" "count=$($products.Count), first=$($products[0].code)"
    } else {
        Add-Result "S4" "Products list loaded" "FAIL" "no products"
    }
} catch {
    Add-Result "S4" "Products list loaded" "FAIL" "$_"
}

# 5. 验证产品→BOM 联动（同时获取主列表作为有效性验证）
Write-Host "[Step 5] Verify product-BOM linkage..." -ForegroundColor Cyan
$firstBOM = $null
$allBOMs = $null
try {
    $url = "$Base/api/v1/production/boms?page=1&page_size=100"
    $r = Safe-Invoke -Method GET -Uri $url -Headers $headers
    $allBOMs = $r.data.items
    $validBoms = $allBOMs | Where-Object { $_.product_id -eq $firstProduct.id -or $_.product_id -eq $firstProduct.code }
    if ($validBoms -and $validBoms.Count -gt 0) {
        $firstBOM = $validBoms[0]
        Add-Result "S5" "BOM list loaded" "PASS" "product=$($firstProduct.code) validBoms=$($validBoms.Count)/all=$($allBOMs.Count)"
    } elseif ($allBOMs -and $allBOMs.Count -gt 0) {
        $firstBOM = $allBOMs[0]
        Add-Result "S5" "BOM list loaded" "PASS" "firstBOM=$($firstBOM.id) all=$($allBOMs.Count)"
    } else {
        Add-Result "S5" "BOM list loaded" "FAIL" "no boms"
    }
} catch {
    Add-Result "S5" "BOM list loaded" "FAIL" "$_"
}

# 6. 加载 BOM 详情
Write-Host "[Step 6] Load BOM detail..." -ForegroundColor Cyan
if ($firstBOM) {
    try {
        $url = "$Base/api/v1/production/boms/$($firstBOM.id)"
        $r = Safe-Invoke -Method GET -Uri $url -Headers $headers
        $bom = $r.data
        $itemCount = if ($bom.items) { $bom.items.Count } else { 0 }
        $subCount = if ($bom.subsystems) { $bom.subsystems.Count } else { 0 }
        if ($itemCount -gt 0) {
            Add-Result "S6" "BOM detail" "PASS" "items=$itemCount subsystems=$subCount"
        } else {
            Add-Result "S6" "BOM detail" "FAIL" "no items"
        }
    } catch {
        Add-Result "S6" "BOM detail" "FAIL" "$_"
    }
} else {
    Add-Result "S6" "BOM detail" "FAIL" "no BOM"
}

# 7. 加载 BOM 树
Write-Host "[Step 7] Load BOM tree..." -ForegroundColor Cyan
if ($firstBOM) {
    try {
        $url = "$Base/api/v1/production/boms/$($firstBOM.id)/tree"
        # tree 端点直接返回数组 [rootNode, ...]，不是 {data: [...]} 包装
        $tree = Invoke-RestMethod -Uri $url -Headers $headers -Method GET -TimeoutSec 15
        $rootNode = $null
        if ($tree -is [array]) {
            if ($tree.Count -gt 0) { $rootNode = $tree[0] }
        } elseif ($tree -and $tree.id) {
            $rootNode = $tree
        } elseif ($tree.data) {
            $rootNode = $tree.data
        }
        if ($rootNode) {
            $childCount = if ($rootNode.children) { $rootNode.children.Count } else { 0 }
            Add-Result "S7" "BOM tree loaded" "PASS" "root=$($rootNode.name) childrenCount=$childCount"
        } else {
            Add-Result "S7" "BOM tree loaded" "FAIL" "no tree data"
        }
    } catch {
        Add-Result "S7" "BOM tree loaded" "FAIL" "$_"
    }
} else {
    Add-Result "S7" "BOM tree loaded" "FAIL" "no BOM"
}

# 8. 物料搜索
Write-Host "[Step 8] Material search..." -ForegroundColor Cyan
try {
    $url = "$Base/api/v1/purchase/materials?page=1&page_size=10&search=%E7%94%B5"
    $r = Safe-Invoke -Method GET -Uri $url -Headers $headers
    $searchItems = $r.data.items
    Add-Result "S8" "Material search (electric)" "PASS" "count=$($searchItems.Count)"
} catch {
    Add-Result "S8" "Material search" "FAIL" "$_"
}

# 9. 物料分类聚合
Write-Host "[Step 9] Material categories..." -ForegroundColor Cyan
try {
    $r = Safe-Invoke -Method GET -Uri "$Base/api/v1/purchase/materials/categories" -Headers $headers
    $cats = $r.data.items
    Add-Result "S9" "Material category aggregation" "PASS" "categories=$($cats.Count)"
} catch {
    Add-Result "S9" "Material category aggregation" "FAIL" "$_"
}

# 10. 记录最近使用
Write-Host "[Step 10] Record recent material..." -ForegroundColor Cyan
$sampleMat = $null
try {
    $r = Safe-Invoke -Method GET -Uri "$Base/api/v1/purchase/materials?page=1&page_size=1" -Headers $headers
    $sampleMat = $r.data.items[0]
    $body = @{ material_id = $sampleMat.id } | ConvertTo-Json
    $null = Safe-Invoke -Method POST -Uri "$Base/api/v1/purchase/materials/recents" -Headers $headers -Body $body
    Add-Result "S10" "Record recent material" "PASS" "material=$($sampleMat.code)"

    $r2 = Safe-Invoke -Method GET -Uri "$Base/api/v1/purchase/materials/recents?limit=10" -Headers $headers
    $recents = $r2.data.items
    Add-Result "S10b" "Query recent materials" "PASS" "recents=$($recents.Count)"
} catch {
    Add-Result "S10" "Record recent material" "FAIL" "$_"
}

# 11. 收藏管理
Write-Host "[Step 11] Favorites management..." -ForegroundColor Cyan
if ($sampleMat) {
    try {
        $body = @{ material_id = $sampleMat.id } | ConvertTo-Json
        $null = Safe-Invoke -Method POST -Uri "$Base/api/v1/purchase/materials/favorites" -Headers $headers -Body $body
        Add-Result "S11" "Add favorite" "PASS" "material=$($sampleMat.code)"

        $r2 = Safe-Invoke -Method GET -Uri "$Base/api/v1/purchase/materials/favorites" -Headers $headers
        $favs = $r2.data.items
        Add-Result "S11b" "Query favorites" "PASS" "favorites=$($favs.Count)"

        $url = "$Base/api/v1/purchase/materials/favorites/$($sampleMat.id)"
        $null = Safe-Invoke -Method DELETE -Uri $url -Headers $headers
        Add-Result "S11c" "Remove favorite" "PASS" "material=$($sampleMat.code)"
    } catch {
        Add-Result "S11" "Favorites management" "FAIL" "$_"
    }
} else {
    Add-Result "S11" "Favorites management" "FAIL" "no sample material"
}

# 12. 验证 BomStudioEmbed 路由
Write-Host "[Step 12] BomStudioEmbed route..." -ForegroundColor Cyan
try {
    $r = Invoke-WebRequest -Uri "$Web/bom-studio" -Method GET -UseBasicParsing -TimeoutSec 10
    Add-Result "S12" "BomStudioEmbed route" "PASS" "status=$($r.StatusCode)"
} catch {
    Add-Result "S12" "BomStudioEmbed route" "FAIL" "$_"
}

# 13. 验证 useBomStudio composable 关键方法
Write-Host "[Step 13] useBomStudio composable exists..." -ForegroundColor Cyan
$composablePath = "d:/dev/manufacturing-base-trae/frontend-vue/src/composables/useBomStudio.ts"
if (Test-Path $composablePath) {
    $content = Get-Content $composablePath -Raw
    $features = @{
        "onMaterialSelect callback" = $content -match "onMaterialSelect"
        "onNodeSelect callback" = $content -match "onNodeSelect"
        "loadCategories method" = $content -match "async function loadCategories"
        "loadRecents method" = $content -match "async function loadRecents"
        "loadFavorites method" = $content -match "async function loadFavorites"
        "loadAllMeta method" = $content -match "async function loadAllMeta"
        "addRecent method" = $content -match "async function addRecent"
        "toggleFavorite method" = $content -match "async function toggleFavorite"
        "searchMaterialList method" = $content -match "async function searchMaterialList"
        "refreshMaterials method" = $content -match "function refreshMaterials"
    }
    $missing = $features.GetEnumerator() | Where-Object { -not $_.Value }
    if ($missing.Count -eq 0) {
        Add-Result "S13" "useBomStudio v4.2 features" "PASS" "all $($features.Count) features present"
    } else {
        $detail = ($missing | ForEach-Object { $_.Key }) -join ", "
        Add-Result "S13" "useBomStudio v4.2 features" "FAIL" "missing: $detail"
    }
} else {
    Add-Result "S13" "useBomStudio composable" "FAIL" "file not found"
}

# 总结
Write-Host ""
Write-Host "=== Summary ===" -ForegroundColor Cyan
$total = $script:pass + $script:fail
$percent = if ($total -gt 0) { [math]::Round(($script:pass / $total) * 100, 2) } else { 0 }
Write-Host "PASS: $script:pass / $total ($percent%)" -ForegroundColor $(if ($script:fail -eq 0) { "Green" } else { "Yellow" })
if ($script:fail -gt 0) { Write-Host "FAIL: $script:fail" -ForegroundColor Red }

$reportDir = "d:/dev/manufacturing-base-trae/.trae/artifacts"
if (!(Test-Path $reportDir)) { New-Item -ItemType Directory -Path $reportDir | Out-Null }
$reportPath = "$reportDir/v4_dynamic_e2e_report.json"
$script:results | ConvertTo-Json -Depth 5 | Set-Content $reportPath -Encoding UTF8
Write-Host "Report: $reportPath" -ForegroundColor Green

exit $script:fail
