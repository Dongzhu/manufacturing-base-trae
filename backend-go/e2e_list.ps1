$token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwidXNlcm5hbWUiOiJhZG1pbiIsInJvbGVzIjpbImFkbWluIl0sInRva2VuX3R5cGUiOiJhY2Nlc3MiLCJleHAiOjE3ODM1NTUzODgsImlhdCI6MTc4MzQ2ODk4OCwianRpIjoiZGEyYjE2YjktNzk4OS00ZDVhLTljZWUtYmQ5YTZjMDZiOGQwIn0.GYMH3wX8X9tVibbpmhJP1BOnyFLrJAiA4QiY9ppqpyY"
$headers = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }
$base = "http://localhost:15055"

# List products
$products = Invoke-RestMethod -Uri "$base/api/v1/production/products?page=1&page_size=20" -Headers $headers -Method Get
Write-Output "Total products: $($products.data.total)"
$products.data.items | ForEach-Object { Write-Output "  $($_.id) | $($_.code) | $($_.name)" }

# List existing BOMs
$boms = Invoke-RestMethod -Uri "$base/api/v1/production/boms?page=1&page_size=10" -Headers $headers -Method Get
Write-Output "`nTotal BOMs: $($boms.data.total)"
$boms.data.items | ForEach-Object { Write-Output "  $($_.id) | product=$($_.product_id) | version=$($_.version)" }
