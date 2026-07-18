$ErrorActionPreference = "Continue"
$base = "http://localhost:15055/api/v1"

$r1 = Invoke-RestMethod -Uri "$base/auth/login" -Method POST -ContentType "application/json" -Body '{"username":"admin","password":"admin123"}' -UseBasicParsing -TimeoutSec 10
$token = $r1.data.access_token
$auth = @{ Authorization = "Bearer $token" }

$projectId = "a0000001-0000-0000-0000-000000000001"
$body = '{"bom_no":"BOM-DBG-1","version":"1.0","remark":"DBG"}'

# Use HttpClient to get raw response
$http = New-Object System.Net.Http.HttpClient
$req = New-Object System.Net.Http.HttpRequestMessage -ArgumentList ([System.Net.Http.HttpMethod]::Post, "$base/bom-scope/project/$projectId")
$req.Content = New-Object System.Net.Http.StringContent -ArgumentList $body, [System.Text.Encoding]::UTF8, "application/json"
$req.Headers.Add("Authorization", "Bearer $token")
$resp = $http.SendAsync($req).GetAwaiter().GetResult()
$content = $resp.Content.ReadAsStringAsync().GetAwaiter().GetResult()
Write-Host "Status: $($resp.StatusCode)"
Write-Host "Content: $content"
