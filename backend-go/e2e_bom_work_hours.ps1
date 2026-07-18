$base = "http://localhost:15055/api/v1"
$logins = @{"username"="admin";"password"="admin123"}
$token = ""
$fail = 0
$pass = 0

Write-Host "=== 1. Login ===" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ($logins | ConvertTo-Json)
    $token = $r.data.token
    if (-not $token) { $token = $r.data.access_token }
    Write-Host "  token ok" -ForegroundColor Green
    $pass++
}
catch {
    Write-Host "  [FAIL] login: $_" -ForegroundColor Red
    exit 1
}

$hdr = @{ "Authorization" = "Bearer $token" }
$jsonHdr = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }

Write-Host "=== 2. Create product ===" -ForegroundColor Cyan
$productId = ""
try {
    $body = @{ code = ("WH-PROD-" + [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()); name = "work hours test product"; unit = "pcs" } | ConvertTo-Json
    $r = Invoke-RestMethod -Method Post -Uri "$base/production/products" -Headers $jsonHdr -Body $body
    $productId = $r.data.id
    Write-Host "  productId=$productId" -ForegroundColor Green
    $pass++
}
catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red
    $fail++
}

Write-Host "=== 2b. Get 3 existing materials ===" -ForegroundColor Cyan
$matIds = @()
try {
    $r = Invoke-RestMethod -Method Get -Uri "$base/purchase/materials?page=1&page_size=3" -Headers $hdr
    foreach ($m in $r.data.items) {
        $matIds += $m.id
    }
    Write-Host "  Got $($matIds.Count) materials" -ForegroundColor Green
    $pass++
}
catch {
    Write-Host "  [FAIL] $_" -ForegroundColor Red
    $fail++
}

Write-Host "=== 3. Create BOM with 3 items ===" -ForegroundColor Cyan
$bomId = ""
if ($productId -and $matIds.Count -eq 3) {
    try {
        $items = @(
            @{ material_id = $matIds[0]; quantity = 5; unit = "pcs"; sort_order = 1; process_stage = "OP-010"; workstation = "WS-A"; setup_minutes = 10; run_minutes = 2 },
            @{ material_id = $matIds[1]; quantity = 3; unit = "pcs"; sort_order = 2; process_stage = "OP-010"; workstation = "WS-B"; setup_minutes = 5; run_minutes = 4 },
            @{ material_id = $matIds[2]; quantity = 2; unit = "pcs"; sort_order = 3; process_stage = "OP-020"; workstation = "WS-A"; setup_minutes = 3; run_minutes = 1 }
        )
        $body = @{ product_id = $productId; version = "1.0"; items = $items } | ConvertTo-Json -Depth 5
        $r = Invoke-RestMethod -Method Post -Uri "$base/production/boms" -Headers $jsonHdr -Body $body
        $bomId = $r.data.id
        Write-Host "  bomId=$bomId" -ForegroundColor Green
        $pass++
    }
    catch {
        Write-Host "  [FAIL] $_" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 4. GET work-hours ===" -ForegroundColor Cyan
$summary = $null
if ($bomId) {
    try {
        $r = Invoke-RestMethod -Method Get -Uri "$base/production/boms/$bomId/work-hours" -Headers $hdr
        $summary = $r.data
        Write-Host "  bom_no=$($summary.bom_no)" -ForegroundColor Green
        $pass++
    }
    catch {
        Write-Host "  [FAIL] $_" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 5. Verify items array >= 3 ===" -ForegroundColor Cyan
if ($summary) {
    if ($summary.items.Count -ge 3) {
        Write-Host "  items.Count=$($summary.items.Count)" -ForegroundColor Green
        $pass++
    }
    else {
        Write-Host "  [FAIL] items.Count=$($summary.items.Count)" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 6. Verify totals ===" -ForegroundColor Cyan
if ($summary) {
    $expSetup = 18
    $expRun = 24
    $expGrand = 42
    $actSetup = [double]$summary.total_setup_minutes
    $actRun = [double]$summary.total_run_minutes
    $actGrand = [double]$summary.grand_total_minutes
    if (($actSetup -eq $expSetup) -and ($actRun -eq $expRun) -and ($actGrand -eq $expGrand)) {
        Write-Host "  setup=$actSetup, run=$actRun, grand=$actGrand" -ForegroundColor Green
        $pass++
    }
    else {
        Write-Host "  [FAIL] expected setup=$expSetup run=$expRun grand=$expGrand, actual setup=$actSetup run=$actRun grand=$actGrand" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 7. Verify by_process_stage ===" -ForegroundColor Cyan
if ($summary) {
    $groups = $summary.by_process_stage
    if ($groups.Count -eq 2) {
        $op010 = $null
        $op020 = $null
        foreach ($g in $groups) {
            if ($g.process_stage -eq "OP-010") { $op010 = $g }
            if ($g.process_stage -eq "OP-020") { $op020 = $g }
        }
        if ($op010 -and $op020 -and ([double]$op010.total_minutes -eq 37) -and ($op010.items_count -eq 2) -and ([double]$op020.total_minutes -eq 5) -and ($op020.items_count -eq 1)) {
            Write-Host "  OP-010: 2 items, 37min; OP-020: 1 item, 5min" -ForegroundColor Green
            $pass++
        }
        else {
            Write-Host "  [FAIL] group data incorrect" -ForegroundColor Red
            $fail++
        }
    }
    else {
        Write-Host "  [FAIL] expected 2 groups, got $($groups.Count)" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 8. Verify by_workstation ===" -ForegroundColor Cyan
if ($summary) {
    $groups = $summary.by_workstation
    if ($groups.Count -eq 2) {
        $wsA = $null
        $wsB = $null
        foreach ($g in $groups) {
            if ($g.workstation -eq "WS-A") { $wsA = $g }
            if ($g.workstation -eq "WS-B") { $wsB = $g }
        }
        if ($wsA -and $wsB -and ([double]$wsA.total_minutes -eq 25) -and ($wsA.items_count -eq 2) -and ([double]$wsB.total_minutes -eq 17) -and ($wsB.items_count -eq 1)) {
            Write-Host "  WS-A: 2 items, 25min; WS-B: 1 item, 17min" -ForegroundColor Green
            $pass++
        }
        else {
            Write-Host "  [FAIL] workstation group data incorrect" -ForegroundColor Red
            $fail++
        }
    }
    else {
        Write-Host "  [FAIL] expected 2 groups, got $($groups.Count)" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 9. Verify hours = minutes/60 ===" -ForegroundColor Cyan
if ($summary) {
    $expHours = [math]::Round([double]$summary.grand_total_minutes / 60.0, 2)
    $actHours = [double]$summary.grand_total_hours
    if ($expHours -eq $actHours) {
        Write-Host "  hours=$actHours (= $expHours)" -ForegroundColor Green
        $pass++
    }
    else {
        Write-Host "  [FAIL] hours expected=$expHours, actual=$actHours" -ForegroundColor Red
        $fail++
    }
}

Write-Host "=== 10. Invalid BOM returns error ===" -ForegroundColor Cyan
try {
    Invoke-RestMethod -Method Get -Uri "$base/production/boms/INVALID_ID/work-hours" -Headers $hdr -ErrorAction Stop
    Write-Host "  [FAIL] no error returned" -ForegroundColor Red
    $fail++
}
catch {
    $resp = $_.Exception.Response
    $code = 0
    if ($resp) {
        $code = [int]$resp.StatusCode
    }
    if (($code -eq 404) -or ($code -eq 500)) {
        Write-Host "  code=$code" -ForegroundColor Green
        $pass++
    }
    else {
        Write-Host "  [WARN] code=$code" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "=== Summary ===" -ForegroundColor Cyan
Write-Host "PASS: $pass" -ForegroundColor Green
Write-Host "FAIL: $fail" -ForegroundColor Red
if ($fail -eq 0) { exit 0 } else { exit 1 }
