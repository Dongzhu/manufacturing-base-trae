$paths = @(
  'd:\dev\manufacturing-base-trae\database\seed_data',
  'd:\dev\manufacturing-base-trae\database\test-data',
  'd:\dev\manufacturing-base-trae\db_script',
  'd:\dev\manufacturing-base-trae\backend-go\database'
)
Get-ChildItem -Recurse -Path $paths -Include *.sql -File -ErrorAction SilentlyContinue | ForEach-Object {
  $p = $_.FullName
  $b = [System.IO.File]::ReadAllBytes($p)
  if ($b.Length -ge 3 -and $b[0] -eq 0xEF -and $b[1] -eq 0xBB -and $b[2] -eq 0xBF) {
    Write-Output ('BOM: ' + $p)
  }
}
