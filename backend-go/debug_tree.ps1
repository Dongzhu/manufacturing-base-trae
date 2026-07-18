$r = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -TimeoutSec 10
$token = $r.data.access_token
$h = @{ Authorization = "Bearer $token" }

$allBOMs = (Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/boms?page=1&page_size=10" -Headers $h).data.items
$bom = $allBOMs[0]

# Use Invoke-RestMethod directly to see the data structure
$tree = Invoke-RestMethod -Uri "http://localhost:15055/api/v1/production/boms/$($bom.id)/tree" -Headers $h -TimeoutSec 10
Write-Host "Tree type:" $tree.GetType().Name
Write-Host "Tree is array:" ($tree -is [array])
Write-Host "Tree count:" $tree.Count
Write-Host "First item id:" $tree[0].id
Write-Host "First item name:" $tree[0].name
