$exe = "D:\dev\manufacturing-base-trae\backend-go\server.exe"
$proc = Start-Process -FilePath $exe -WorkingDirectory "D:\dev\manufacturing-base-trae\backend-go" -PassThru -WindowStyle Hidden
Write-Host "PID: $($proc.Id)"
Start-Sleep -Seconds 3
$running = Get-Process -Id $proc.Id -ErrorAction SilentlyContinue
if ($running) {
    Write-Host "Server is running"
} else {
    Write-Host "Server failed to start"
}
