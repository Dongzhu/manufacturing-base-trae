$token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwidXNlcm5hbWUiOiJhZG1pbiIsInJvbGVzIjpbImFkbWluIl0sInRva2VuX3R5cGUiOiJhY2Nlc3MiLCJleHAiOjE3ODM1NTY3MDcsImlhdCI6MTc4MzQ3MDMwNywianRpIjoiMjljZGEyNmEtMGI1Mi00ZWY4LTg5ODQtZjVmY2NiNTAyZWUzIn0.nyPdjTwDUXMkSqQGGBF2AIm0tM-5tx7kzIgA5dlgsKc"
$headers = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }
$base = "http://localhost:15055"

# 1) Get product
$products = Invoke-RestMethod -Uri "$base/api/v1/production/products?page=1&page_size=20" -Headers $headers -Method Get
# Use the product from the e2e_bom.json
$productId = "PROD-007"
Write-Output "PRODUCT_ID=$productId"

# 2) Create BOM (使用时间戳保证唯一版本号，避免重复键冲突)
Write-Output "`n=== 1. Create BOM ==="
$ts = (Get-Date).ToString("yyyyMMddHHmmss")
$bomBody = @"
{
  "product_id": "PROD-007",
  "version": "p2-$ts",
  "is_active": true,
  "items": [
    { "material_id": "10000000-0000-0000-0000-000000000001", "quantity": 1, "unit": "pcs" }
  ]
}
"@
$bomBody | Set-Content "e2e_bom_runtime.json"
$bom = Invoke-RestMethod -Uri "$base/api/v1/production/boms" -Headers $headers -Method Post -InFile "e2e_bom_runtime.json"
if ($bom.code -ne 0) {
  Write-Output "BOM create failed: $($bom.message)"
  exit 1
}
$bomId = $bom.data.id
Write-Output "BOM_ID=$bomId"

# 3) Lock state
Write-Output "`n=== 2. P2 - Get Lock ==="
$lock = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/lock" -Headers $headers -Method Get
$lock | ConvertTo-Json -Depth 3

# 4) Conflict check
Write-Output "`n=== 3. P2 - Conflict Check ==="
$check = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/conflict/check" -Headers $headers -Method Post -InFile "e2e_conflict.json"
$check | ConvertTo-Json -Depth 3

# 5) Batch create items (need bom_id in body since URL has no :id)
Write-Output "`n=== 4. P2 - Batch Create BOM Items ==="
$itemsJson = "[{`"bom_id`": `"$bomId`", `"material_id`": `"10000000-0000-0000-0000-000000000001`", `"quantity`": 1, `"unit`": `"pcs`", `"level`": 1}]"
$itemsJson | Set-Content "e2e_items_runtime.json"
$create = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/items/batch-create" -Headers $headers -Method Post -InFile "e2e_items_runtime.json"
$create | ConvertTo-Json -Depth 3

# 6) Undo stack after
Write-Output "`n=== 5. P2 - Undo Stack (after create) ==="
$undo2 = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/undo-stack" -Headers $headers -Method Get
$undo2 | ConvertTo-Json -Depth 3

# 7) Save as template
Write-Output "`n=== 6. P2 - Save as Template ==="
$saveTpl = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/product/$productId/$bomId/save-as-template" -Headers $headers -Method Post -InFile "e2e_template.json"
$saveTpl | ConvertTo-Json -Depth 3

# 8) Undo
Write-Output "`n=== 7. P2 - Undo ==="
$undo3 = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/undo" -Headers $headers -Method Post -InFile "e2e_empty.json"
$undo3 | ConvertTo-Json -Depth 3

# 9) Redo
Write-Output "`n=== 8. P2 - Redo ==="
$redo = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/redo" -Headers $headers -Method Post -InFile "e2e_empty.json"
$redo | ConvertTo-Json -Depth 3
