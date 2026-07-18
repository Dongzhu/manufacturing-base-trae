$srcPath = 'd:\dev\manufacturing-base-trae\frontend-vue\src'
$files = Get-ChildItem -Path $srcPath -Recurse -Filter '*.vue'
$count = 0
$fileCount = 0
foreach ($f in $files) {
    try {
        $content = [System.IO.File]::ReadAllText($f.FullName, [System.Text.Encoding]::UTF8)
        if ($content.Contains('<<</')) {
            $newContent = $content.Replace('<<</', '</')
            [System.IO.File]::WriteAllText($f.FullName, $newContent, (New-Object System.Text.UTF8Encoding $false))
            $m = [regex]::Matches($content, '<<</')
            $count += $m.Count
            $fileCount++
            Write-Host ("Fixed " + $m.Count.ToString() + " in " + $f.Name)
        }
    } catch {
        Write-Host ("Error processing " + $f.Name + ": " + $_.Exception.Message)
    }
}
Write-Host ("")
Write-Host ("Total files fixed: " + $fileCount.ToString())
Write-Host ("Total replacements: " + $count.ToString())
