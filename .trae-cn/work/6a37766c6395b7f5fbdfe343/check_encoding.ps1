$paths = @(
  'd:\dev\manufacturing-base-trae\database\seed_data',
  'd:\dev\manufacturing-base-trae\database\test-data',
  'd:\dev\manufacturing-base-trae\db_script',
  'd:\dev\manufacturing-base-trae\backend-go\database'
)
$out = @()
Get-ChildItem -Recurse -Path $paths -Include *.sql -File -ErrorAction SilentlyContinue | ForEach-Object {
  $p = $_.FullName
  $b = [System.IO.File]::ReadAllBytes($p)
  $len = $b.Length
  $hasBom = $false
  if ($len -ge 3 -and $b[0] -eq 0xEF -and $b[1] -eq 0xBB -and $b[2] -eq 0xBF) { $hasBom = $true }
  # crude utf8 validity check
  $bad = 0
  $i = 0
  if ($hasBom) { $i = 3 }
  while ($i -lt $len) {
    $x = $b[$i]
    if ($x -lt 0x80) { $i++; continue }
    elseif ($x -ge 0xC2 -and $x -le 0xDF) {
      if ($i+1 -ge $len -or $b[$i+1] -lt 0x80 -or $b[$i+1] -gt 0xBF) { $bad++; $i+=2 } else { $i+=2 }
    } elseif ($x -ge 0xE0 -and $x -le 0xEF) {
      if ($i+2 -ge $len -or $b[$i+1] -lt 0x80 -or $b[$i+1] -gt 0xBF -or $b[$i+2] -lt 0x80 -or $b[$i+2] -gt 0xBF) { $bad++; $i+=3 } else { $i+=3 }
    } else { $bad++; $i++ }
  }
  $out += [pscustomobject]@{ Path=$p; HasBOM=$hasBom; InvalidSeq=$bad; Size=$len }
}
$out | Where-Object { $_.HasBOM -or $_.InvalidSeq -gt 0 } | Format-Table -AutoSize
