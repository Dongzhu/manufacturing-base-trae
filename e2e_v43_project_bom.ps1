# E2E 测试 v4.3 项目级 BOM 动态切换与拆解
$ErrorActionPreference = "Stop"
$base = "http://localhost:15055/api/v1"
$results = New-Object System.Collections.ArrayList

function Check-Result($name, $pass, $detail) {
  $script:results.Add(@{ name = $name; pass = $pass; detail = $detail }) | Out-Null
  $status = if ($pass) { "[PASS]" } else { "[FAIL]" }
  Write-Host "$status $name :: $detail"
}

# 1. 登录
$resp1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}'
$token = $resp1.data.access_token
$auth = @{ Authorization = "Bearer $token" }
Check-Result "1. 登录" ($null -ne $token) ("token_len=" + $token.Length)

# 2. 列出可选项目
$resp2 = Invoke-RestMethod -Uri "$base/bom-scope/projects/options" -Headers $auth -Method GET
$projects = $resp2.data.items
Check-Result "2. listProjectOptions" ($projects.Count -gt 0) ("项目数=" + $projects.Count)

if ($projects.Count -gt 0) {
  $proj = $projects[0]
  $projectId = $proj.id
  Write-Host ("  使用项目: " + $proj.code + " (" + $projectId + ")")

  # 3. 获取项目BOM树
  $resp3 = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId/tree" -Headers $auth -Method GET
  Check-Result "3. getProjectBOMsTree" ($null -ne $resp3.data) ("项目级BOM=" + $resp3.data.roots.Count + ", 总BOM=" + $resp3.data.total_boms)

  # 4. 创建项目级BOM
  $bomNo = "BOM-E2E-" + [DateTimeOffset]::Now.ToUnixTimeSeconds()
  $body4 = @{ bom_no = $bomNo; version = "1.0"; remark = "E2E v4.3 测试创建" } | ConvertTo-Json
  $resp4 = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId" -Headers $auth -Method POST -ContentType "application/json" -Body $body4
  $projectBOMId = $resp4.data.id
  Check-Result "4. 创建项目级BOM" ($null -ne $projectBOMId) ("BOM_ID=" + $projectBOMId + ", BOM_NO=" + $bomNo)

  # 5. 列出批次
  $resp5 = Invoke-RestMethod -Uri "$base/projects/batches" -Headers $auth -Method GET
  $batchList = $resp5.data.items
  if ($batchList.Count -gt 0) {
    $batchId = $batchList[0].id
    Write-Host ("  使用批次: " + $batchList[0].lot_no + " (" + $batchId + ")")

    # 5a. 拆解项目级 → 批次级
    $batchBomNo = $bomNo + "-B01"
    $body5 = @{ parent_bom_id = $projectBOMId; bom_no = $batchBomNo; version = "1.0"; remark = "E2E v4.3 拆解测试" } | ConvertTo-Json
    $resp5a = Invoke-RestMethod -Uri "$base/bom-scope/batch/$batchId" -Headers $auth -Method POST -ContentType "application/json" -Body $body5
    $batchBOMId = $resp5a.data.id
    Check-Result "5. 项目BOM拆解为批次BOM" ($null -ne $batchBOMId) ("BATCH_BOM_ID=" + $batchBOMId)

    # 6. 列出产品
    $resp6 = Invoke-RestMethod -Uri "$base/production/products?page=1&page_size=10" -Headers $auth -Method GET
    $productList = $resp6.data.items
    if ($productList.Count -gt 0) {
      $productId = $productList[0].id
      Write-Host ("  使用产品: " + $productList[0].code + " (" + $productId + ")")

      # 6a. 拆解批次级 → 产品级
      $prodBomNo = $batchBomNo + "-P01"
      $body6 = @{ parent_bom_id = $batchBOMId; bom_no = $prodBomNo; version = "1.0"; remark = "E2E v4.3 二级拆解" } | ConvertTo-Json
      $resp6a = Invoke-RestMethod -Uri "$base/bom-scope/product/$productId" -Headers $auth -Method POST -ContentType "application/json" -Body $body6
      $productBOMId = $resp6a.data.id
      Check-Result "6. 批次BOM拆解为产品BOM" ($null -ne $productBOMId) ("PRODUCT_BOM_ID=" + $productBOMId)
    } else {
      Check-Result "6. 批次BOM拆解为产品BOM" $false "无可用产品"
    }
  } else {
    Check-Result "5. 项目BOM拆解为批次BOM" $false "无可用批次"
    Check-Result "6. 批次BOM拆解为产品BOM" $false "无可用产品"
  }

  # 7-10. 验证树形结构
  Start-Sleep -Seconds 1
  $respTree = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId/tree" -Headers $auth -Method GET
  $foundNew = $false
  $foundBatch = $false
  $foundProduct = $false
  foreach ($root in $respTree.data.roots) {
    if ($root.bom.id -eq $projectBOMId) {
      $foundNew = $true
      foreach ($b in $root.children) {
        if ($b.bom.id -eq $batchBOMId) {
          $foundBatch = $true
          foreach ($p in $b.children) {
            if ($p.bom.id -eq $productBOMId) { $foundProduct = $true }
          }
        }
      }
    }
  }
  Check-Result "7. 树形结构包含新建项目BOM" $foundNew ("found=" + $foundNew)
  Check-Result "8. 树形结构包含批次BOM" $foundBatch ("found=" + $foundBatch)
  Check-Result "9. 树形结构包含产品BOM" $foundProduct ("found=" + $foundProduct)
  Check-Result "10. 三级层级一致性" ($foundNew -and $foundBatch -and $foundProduct) "项目→批次→产品 链路完整"
}

Write-Host ""
Write-Host "========== E2E v4.3 总结 =========="
$passCount = 0
foreach ($r in $results) { if ($r.pass) { $passCount++ } }
$totalCount = $results.Count
Write-Host ("通过: " + $passCount + " / " + $totalCount)
if ($passCount -eq $totalCount) { Write-Host "[ALL PASS] 全部通过" } else { Write-Host "[FAIL] 存在失败" }
