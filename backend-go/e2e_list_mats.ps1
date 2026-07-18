$token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwidXNlcm5hbWUiOiJhZG1pbiIsInJvbGVzIjpbImFkbWluIl0sInRva2VuX3R5cGUiOiJhY2Nlc3MiLCJleHAiOjE3ODM1NTU5NTksImlhdCI6MTc4MzQ2OTU1OSwianRpIjoiYzJiMDk3ZTAtNmMyNy00NDBlLTllMDUtNzAyM2E2ZGRhMTZjIn0.LX2D2KX6vmbeTU-VScmGwdx3j4jiQC0EoY_5EMa1oOo"
$headers = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }
$base = "http://localhost:15055"

# List materials - find the right endpoint
try {
  $m = Invoke-RestMethod -Uri "$base/api/v1/purchase/materials?page=1&page_size=10" -Headers $headers -Method Get
  $m.data.items | ForEach-Object { Write-Output "$($_.id) | $($_.code) | $($_.name)" }
} catch { Write-Output "purchase/materials: $($_.Exception.Message)" }
