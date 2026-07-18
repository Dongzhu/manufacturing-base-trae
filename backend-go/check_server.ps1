Get-Process -Name server -ErrorAction SilentlyContinue | Select-Object Id,Name,StartTime | Format-Table -AutoSize
