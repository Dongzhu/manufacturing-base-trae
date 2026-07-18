# E2E v4.3 Project-Level BOM Dynamic Switch & Decompose (PS5 compat)
$base = "http://localhost:15055/api/v1"
$script:passCount = 0
$script:failCount = 0

function Check-Result($name, $pass, $detail) {
  if ($pass) { $script:passCount++ } else { $script:failCount++ }
  $status = if ($pass) { "[PASS]" } else { "[FAIL]" }
  Write-Host "$status $name :: $detail"
}

# 1. login
$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}'
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }
Check-Result "1. login" ($null -ne $token) ("token_len=" + $token.Length)

# 2. list projects
$r2 = Invoke-RestMethod -Uri "$base/bom-scope/projects/options" -Headers $auth -Method GET
$projects = $r2.data.items
Check-Result "2. listProjectOptions" ($projects.Count -gt 0) ("projects=" + $projects.Count)

$proj = $projects[0]
$projectId = $proj.id
Write-Host ("  project: " + $proj.code + " (" + $projectId + ")")

# 3. get BOM tree
$r3 = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId/tree" -Headers $auth -Method GET
Check-Result "3. getProjectBOMsTree" ($null -ne $r3.data) ("roots=" + $r3.data.roots.Count + ", total=" + $r3.data.total_boms)

# 4. create project BOM
$bomNo = "BOM-E2E-" + [DateTimeOffset]::Now.ToUnixTimeSeconds()
$body4 = @{ bom_no = $bomNo; version = "1.0"; remark = "E2E v4.3" } | ConvertTo-Json
$r4 = Invoke-RestMethod -Uri "$base/bom-scope/project/$projectId" -Headers $auth -Method POST -ContentType "application/json" -Body $body4
$projectBOMId = $r4.data.id
Check-Result "4. createProjectBOM" ($null -ne $projectBOMId) ("BOM_ID=" + $projectBOMId)

# 5. decompose to batch
$r5 = Invoke-RestMethod -Uri "$base/projects/batches" -Headers $auth -Method GET
$batchList = $r5.data.items
$batchBOMId = ""
$pass5 = $false
$detail5 = "no batch"

if ($batchList.Count -gt 0) {
  $batchId = $batchList[0].id
  Write-Host ("  batch: " + $batchList[0].lot_no + " (" + $batchId + ")")
  $batchBomNo = $bomNo + "-B01"
  $body5 = @{ parent_bom_id = $projectBOMId; bom_no = $batchBomNo; version = "1.0"; remark = "v4.3 decompose" } | ConvertTo-Json
  try {
    $r5a = Invoke-RestMethod -Uri "$base/bom-scope/batch/$batchId" -Headers $auth -Method POST -ContentType "application/json" -Body $body5
    $batchBOMId = $r5a.data.id
    $pass5 = $true
    $detail5 = "BATCH_BOM_ID=" + $batchBOMId
  } catch {
    $detail5 = "ERR: " + $_.Exception.Message
  }
}
Check-Result "5. projectBOM_decompose_to_batch" $pass5 $detail5

# 6. decompose to product
$url6 = "$base/production/products?page=1`&page_size=10"
$r6 = Invoke-RestMethod -Uri $url6 -Headers $auth -Method GET
$productList = $r6.data.items
$productBOMId = ""
$pass6 = $false
$detail6 = "no batch or no product"

$hasProduct = ($productList.Count -gt 0)
$hasBatch = ($batchBOMId -ne "")
if ($hasProduct -and $hasBatch) {
  $productId = $productList[0].id
  Write-Host ("  product: " + $productList[0].code + " (" + $productId + ")")
  $prodBomNo = $bomNo + "-P01"
  $body6 = @{ parent_bom_id = $batchBOMId; bom_no = $prodBomNo; version = "1.0"; remark = "v4.3 level2" } | ConvertTo-Json
  try {
    $r6a = Invoke-RestMethod -Uri "$base/bom-scope/product/$productId" -Headers $auth -Method POST -ContentType "application/json" -Body $body6
    $productBOMId = $r6a.data.id
    $pass6 = $true
    $detail6 = "PRODUCT_BOM_ID=" + $productBOMId
  } catch {
    $detail6 = "ERR: " + $_.Exception.Message
  }
}
Check-Result "6. batchBOM_decompose_to_product" $pass6 $detail6

# 7-10. verify tree structure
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
Check-Result "7. tree_contains_new_projectBOM" $foundNew ("found=" + $foundNew)
Check-Result "8. tree_contains_batchBOM" $foundBatch ("found=" + $foundBatch)
Check-Result "9. tree_contains_productBOM" $foundProduct ("found=" + $foundProduct)
Check-Result "10. 3-level_hierarchy_consistency" ($foundNew -and $foundBatch -and $foundProduct) "P->B->P chain complete"

Write-Host ""
Write-Host "========== E2E v4.3 Summary =========="
Write-Host ("PASS: " + $script:passCount + " FAIL: " + $script:failCount)
if ($script:failCount -eq 0) { Write-Host "[ALL PASS]" } else { Write-Host "[HAS FAILURES]" }
