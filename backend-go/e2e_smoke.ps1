$token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwidXNlcm5hbWUiOiJhZG1pbiIsInJvbGVzIjpbImFkbWluIl0sInRva2VuX3R5cGUiOiJhY2Nlc3MiLCJleHAiOjE3ODM1NTUzODgsImlhdCI6MTc4MzQ2ODk4OCwianRpIjoiZGEyYjE2YjktNzk4OS00ZDVhLTljZWUtYmQ5YTZjMDZiOGQwIn0.GYMH3wX8X9tVibbpmhJP1BOnyFLrJAiA4QiY9ppqpyY"
$headers = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }

# 1. List existing products
Write-Output "=== 1. List products ==="
$products = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/products?page=1&page_size=5" -Headers $headers -Method Get
$products | ConvertTo-Json -Depth 3 | Select-Object -First 30

# 2. List existing BOMs
Write-Output "`n=== 2. List BOMs ==="
$boms = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/boms?page=1&page_size=5" -Headers $headers -Method Get
$boms | ConvertTo-Json -Depth 3 | Select-Object -First 30

# 3. List existing BOM config templates (P2)
Write-Output "`n=== 3. List BOM config templates (P2 API) ==="
$templates = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/bom-scope/config-templates" -Headers $headers -Method Get
$templates | ConvertTo-Json -Depth 3 | Select-Object -First 30
