$token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwidXNlcm5hbWUiOiJhZG1pbiIsInJvbGVzIjpbImFkbWluIl0sInRva2VuX3R5cGUiOiJhY2Nlc3MiLCJleHAiOjE3ODM1NTUzODgsImlhdCI6MTc4MzQ2ODk4OCwianRpIjoiZGEyYjE2YjktNzk4OS00ZDVhLTljZWUtYmQ5YTZjMDZiOGQwIn0.GYMH3wX8X9tVibbpmhJP1BOnyFLrJAiA4QiY9ppqpyY"
$headers = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }
$base = "http://localhost:15055"

# Create BOM
Write-Output "=== 1. Create BOM ==="
$bom = Invoke-RestMethod -Uri "$base/api/v1/production/boms" -Headers $headers -Method Post -InFile "e2e_bom.json"
$bom.data | ConvertTo-Json -Depth 3
$bomId = $bom.data.id
$productId = "PROD-001"
Write-Output "BOM_ID=$bomId"

# Step A: Get lock state
Write-Output "`n=== 2. P2 - Get BOM Lock State ==="
$lock = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/lock" -Headers $headers -Method Get
$lock | ConvertTo-Json -Depth 3

# Step B: Get undo stack
Write-Output "`n=== 3. P2 - Undo Stack (initial) ==="
$undo = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/undo-stack" -Headers $headers -Method Get
$undo | ConvertTo-Json -Depth 3

# Step C: Conflict check
Write-Output "`n=== 4. P2 - Conflict Check ==="
$check = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/conflict/check" -Headers $headers -Method Post -InFile "e2e_conflict.json"
$check | ConvertTo-Json -Depth 3

# Step D: Batch create BOM items
Write-Output "`n=== 5. P2 - Batch Create BOM Items ==="
$itemsJson = Get-Content "e2e_items.json" -Raw
$itemsJson = $itemsJson -replace "BOM_PLACEHOLDER", $bomId
$itemsJson | Set-Content "e2e_items_runtime.json"
$create = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/items/batch-create" -Headers $headers -Method Post -InFile "e2e_items_runtime.json"
$create | ConvertTo-Json -Depth 3

# Step E: Undo stack after create
Write-Output "`n=== 6. P2 - Undo Stack (after batch create) ==="
$undo2 = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/undo-stack" -Headers $headers -Method Get
$undo2 | ConvertTo-Json -Depth 3

# Step F: Save as template
Write-Output "`n=== 7. P2 - Save BOM as Template ==="
$saveTpl = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/product/$productId/$bomId/save-as-template" -Headers $headers -Method Post -InFile "e2e_template.json"
$saveTpl | ConvertTo-Json -Depth 3

# Step G: Undo
Write-Output "`n=== 8. P2 - Undo ==="
$undoBody = '{}'
$undoBody | Set-Content "e2e_empty.json"
$undo3 = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/undo" -Headers $headers -Method Post -InFile "e2e_empty.json"
$undo3 | ConvertTo-Json -Depth 3

# Step H: Redo
Write-Output "`n=== 9. P2 - Redo ==="
$redo = Invoke-RestMethod -Uri "$base/api/v1/bom-scope/$bomId/redo" -Headers $headers -Method Post -InFile "e2e_empty.json"
$redo | ConvertTo-Json -Depth 3
