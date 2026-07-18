Stop-Process -Id 73696 -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 2
$still = Get-Process -Id 73696 -ErrorAction SilentlyContinue
if ($still) {
    Write-Host "FAILED: still running"
} else {
    Write-Host "OK: stopped"
}
