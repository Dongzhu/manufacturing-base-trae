# 全链路 E2E 脚本 — 冒烟 (默认) 或完整链路 (-Full)
param(
    [string]$BaseUrl = 'http://localhost:8088/api/v1',
    [string]$Username = 'admin',
    [string]$Password = 'admin123',
    [switch]$Full
)

$ErrorActionPreference = 'Stop'

$ChainCorr = 'c1000001-0000-0000-0000-000000000011'
$ChainBatch = 'b0000001-0000-0000-0000-000000000002'
$ChainPoId = 'e0000001-0000-0000-0000-000000000001'
$ChainMoId = 'e0000001-0000-0000-0000-000000000002'
$PassMeasurements = @{ dimension = 10.0; appearance = '良好' }

function Write-Step([string]$Msg) { Write-Host "-> $Msg" -ForegroundColor Cyan }
function Write-Ok([string]$Msg) { Write-Host "  OK $Msg" -ForegroundColor Green }
function Write-Fail([string]$Msg) { Write-Host "  FAIL $Msg" -ForegroundColor Red; exit 1 }

function Assert-True([bool]$Cond, [string]$Msg) {
    if (-not $Cond) { Write-Fail $Msg }
    Write-Ok $Msg
}

function Build-Uri {
    param([string]$Path, [hashtable]$Query = @{})
    $uri = "$BaseUrl/$($Path.TrimStart('/'))"
    if ($Query.Count -gt 0) {
        $pairs = foreach ($k in $Query.Keys) {
            "$k=$([uri]::EscapeDataString([string]$Query[$k]))"
        }
        $uri += '?' + ($pairs -join '&')
    }
    return $uri
}

function Invoke-Api {
    param(
        [string]$Method = 'GET',
        [string]$Path,
        [hashtable]$Query = @{},
        [object]$Body = $null,
        [string]$Token = $null
    )
    $uri = Build-Uri -Path $Path -Query $Query
    $headers = @{ 'Content-Type' = 'application/json' }
    if ($Token) { $headers['Authorization'] = "Bearer $Token" }
    $params = @{ Method = $Method; Uri = $uri; Headers = $headers }
    if ($null -ne $Body) { $params['Body'] = ($Body | ConvertTo-Json -Depth 8 -Compress) }
    $resp = Invoke-RestMethod @params
    if ($resp.code -ne 0) { throw "$Method $Path failed: $($resp.message)" }
    return $resp.data
}

function Submit-InspectionPass {
    param([string]$InspId, [string]$Token)
    return Invoke-Api -Method POST -Path "quality/inspections/$InspId/submit" -Token $Token -Body @{
        measurements = $PassMeasurements
        remark       = 'E2E auto submit'
    }
}

function Confirm-FieldDoc {
    param([string]$Module, [string]$Id, [string]$Token)
    return Invoke-Api -Method POST -Path "field/$Module/$Id/confirm" -Token $Token
}

function Get-FieldDraft {
    param([string]$Module, [string]$Token, [string[]]$PreferredStatuses = @('draft', 'pending', 'planned', 'in_progress'))
    $list = Invoke-Api -Path "field/$Module" -Query @{ correlation_id = $ChainCorr; page_size = 20 } -Token $Token
    foreach ($st in $PreferredStatuses) {
        $hit = @($list.items | Where-Object { $_.status -eq $st })
        if ($hit.Count -gt 0) { return $hit[0] }
    }
    return $null
}

$modeLabel = if ($Full) { 'Full' } else { 'Smoke' }
Write-Host "`nE2E $modeLabel — $BaseUrl`n" -ForegroundColor Yellow

Write-Step 'health'
$health = Invoke-Api -Path 'health'
Assert-True ($health.status -eq 'ok') "health.status=$($health.status)"

Write-Step 'login'
$login = Invoke-Api -Method POST -Path 'auth/login' -Body @{ username = $Username; password = $Password }
$token = $login.access_token
Write-Ok "user=$($login.user.display_name)"

Write-Step 'projects / batches'
$projects = Invoke-Api -Path 'projects' -Query @{ page = 1; page_size = 5 } -Token $token
Assert-True ($projects.total -ge 1) "projects=$($projects.total)"
$batches = Invoke-Api -Path 'projects/batches' -Query @{ page = 1; page_size = 10 } -Token $token
Write-Ok "batches=$($batches.total)"

Write-Step 'dashboard scope'
$dash = Invoke-Api -Path 'dashboard/summary' -Query @{
    project_id = 'a0000001-0000-0000-0000-000000000001'
    batch_id   = $ChainBatch
} -Token $token
Write-Ok "purchase=$($dash.purchase_orders) production=$($dash.production_orders) pending_iqc=$($dash.pending_inspections)"

Write-Step 'traceability'
$graph = Invoke-Api -Path 'traceability/graph' -Query @{ correlation_id = $ChainCorr } -Token $token
$links = Invoke-Api -Path 'traceability/links' -Query @{ correlation_id = $ChainCorr } -Token $token
Assert-True ($graph.nodes.Count -ge 1) "graph_nodes=$($graph.nodes.Count)"
Write-Ok "links=$($links.links.Count)"

if (-not $Full) {
    Write-Step 'purchase receive (PO-CHAIN-001)'
    $po = Invoke-Api -Path "purchase/orders/$ChainPoId" -Token $token
    if ($po.status -eq 'approved') {
        $po = Invoke-Api -Method POST -Path "purchase/orders/$ChainPoId/ship" -Token $token
        $po = Invoke-Api -Method POST -Path "purchase/orders/$ChainPoId/receive" -Token $token
        Write-Ok "receive status=$($po.status)"
    } elseif ($po.status -in @('shipped')) {
        $po = Invoke-Api -Method POST -Path "purchase/orders/$ChainPoId/receive" -Token $token
        Write-Ok "receive status=$($po.status)"
    } else {
        Write-Ok "skip receive (status=$($po.status))"
    }

    Write-Step 'IQC'
    $insps = Invoke-Api -Path 'quality/inspections' -Query @{ correlation_id = $ChainCorr; page_size = 10 } -Token $token
    $pending = @($insps.items | Where-Object { $_.result -eq 'pending' -and $_.inspection_type -eq 'IQC' })
    if ($pending.Count -gt 0) {
        $iq = Submit-InspectionPass -InspId $pending[0].id -Token $token
        Write-Ok "IQC $($iq.inspection_no) result=$($iq.result)"
    } else {
        Write-Ok 'no pending IQC'
    }

    Write-Step 'field modules'
    foreach ($mod in @('delivery-receipts', 'installations', 'acceptances', 'assets')) {
        $list = Invoke-Api -Path "field/$mod" -Query @{ page_size = 5; correlation_id = $ChainCorr } -Token $token
        Write-Ok "$mod total=$($list.total)"
    }

    Write-Host "`nE2E smoke passed (use -Full for full chain)`n" -ForegroundColor Green
    exit 0
}

Write-Step '[1/9] purchase receive'
$po = Invoke-Api -Path "purchase/orders/$ChainPoId" -Token $token
if ($po.status -eq 'approved') {
    $po = Invoke-Api -Method POST -Path "purchase/orders/$ChainPoId/ship" -Token $token
    $po = Invoke-Api -Method POST -Path "purchase/orders/$ChainPoId/receive" -Token $token
} elseif ($po.status -eq 'shipped') {
    $po = Invoke-Api -Method POST -Path "purchase/orders/$ChainPoId/receive" -Token $token
}
Assert-True ($po.status -in @('received', 'closed')) "PO status=$($po.status)"

Write-Step '[2/9] IQC pass'
$insps = Invoke-Api -Path 'quality/inspections' -Query @{ correlation_id = $ChainCorr; page_size = 20 } -Token $token
$iqPending = @($insps.items | Where-Object { $_.result -eq 'pending' -and $_.inspection_type -eq 'IQC' })
if ($iqPending.Count -ge 1) {
    $iq = Submit-InspectionPass -InspId $iqPending[0].id -Token $token
    Assert-True ($iq.result -eq 'pass') "IQC result=$($iq.result)"
} else {
    $iqDone = @($insps.items | Where-Object { $_.result -eq 'pass' -and $_.inspection_type -eq 'IQC' })
    Assert-True ($iqDone.Count -ge 1) 'IQC already passed'
}

Write-Step '[3/9] production complete'
$mo = Invoke-Api -Path "production/orders/$ChainMoId" -Token $token
if ($mo.status -eq 'in_progress') {
    $mo = Invoke-Api -Method POST -Path "production/orders/$ChainMoId/inspect" -Token $token
    $mo = Invoke-Api -Method POST -Path "production/orders/$ChainMoId/complete" -Token $token
} elseif ($mo.status -eq 'quality_check') {
    $mo = Invoke-Api -Method POST -Path "production/orders/$ChainMoId/complete" -Token $token
} elseif ($mo.status -in @('planned', 'released')) {
    $mo = Invoke-Api -Method POST -Path "production/orders/$ChainMoId/start" -Token $token
    $mo = Invoke-Api -Method POST -Path "production/orders/$ChainMoId/inspect" -Token $token
    $mo = Invoke-Api -Method POST -Path "production/orders/$ChainMoId/complete" -Token $token
}
Assert-True ($mo.status -eq 'completed') "MO status=$($mo.status)"

Write-Step '[4/9] FQC pass'
Start-Sleep -Milliseconds 300
$insps = Invoke-Api -Path 'quality/inspections' -Query @{ correlation_id = $ChainCorr; page_size = 20 } -Token $token
$fqcPending = @($insps.items | Where-Object { $_.result -eq 'pending' -and $_.inspection_type -eq 'FQC' })
if ($fqcPending.Count -ge 1) {
    $fqc = Submit-InspectionPass -InspId $fqcPending[0].id -Token $token
    Assert-True ($fqc.result -eq 'pass') "FQC result=$($fqc.result)"
} else {
    $fqcDone = @($insps.items | Where-Object { $_.result -eq 'pass' -and $_.inspection_type -eq 'FQC' })
    if ($fqcDone.Count -ge 1) {
        Write-Ok 'FQC already passed'
    } else {
        Write-Fail 'no pending or passed FQC (complete production first or run seedPhase8)'
    }
}

Write-Step '[5/9] outbound confirm'
Start-Sleep -Milliseconds 300
$outbound = Invoke-Api -Path 'warehouse/outbound' -Query @{ correlation_id = $ChainCorr; batch_id = $ChainBatch } -Token $token
Assert-True ($outbound.total -ge 1) "outbound count=$($outbound.total)"
$drafts = @($outbound.items | Where-Object { $_.status -eq 'draft' } | Sort-Object { $_.created_at } -Descending)
$ob = if ($drafts.Count -gt 0) { $drafts[0] } else { $null }
if (-not $ob) {
    $ob = @($outbound.items | Where-Object { $_.status -in @('confirmed', 'shipped', 'picked') })[0]
    Assert-True ($null -ne $ob) 'outbound exists'
    Write-Ok "outbound already status=$($ob.status)"
} elseif ($ob.status -eq 'draft') {
    $ob = Invoke-Api -Method POST -Path "warehouse/outbound/$($ob.id)/confirm" -Token $token
    Assert-True ($ob.status -eq 'confirmed') "outbound status=$($ob.status)"
}

Write-Step '[6/9] shipment deliver'
Start-Sleep -Milliseconds 300
$ships = Invoke-Api -Path 'logistics/shipments' -Query @{ correlation_id = $ChainCorr } -Token $token
Assert-True ($ships.total -ge 1) "shipments=$($ships.total)"
$sh = $ships.items[0]
if ($sh.status -eq 'created') {
    $sh = Invoke-Api -Method POST -Path "logistics/shipments/$($sh.id)/shipped" -Token $token
    $sh = Invoke-Api -Method POST -Path "logistics/shipments/$($sh.id)/in_transit" -Token $token
}
if ($sh.status -in @('shipped', 'in_transit', 'created')) {
    $sh = Invoke-Api -Method POST -Path "logistics/shipments/$($sh.id)/delivered" -Token $token
}
Assert-True ($sh.status -eq 'delivered') "shipment status=$($sh.status)"

Write-Step '[7/9] delivery receipt confirm'
Start-Sleep -Milliseconds 300
$dr = Get-FieldDraft -Module 'delivery-receipts' -Token $token -PreferredStatuses @('pending', 'draft')
if ($dr) {
    if ($dr.received_qty -eq 0) {
        $dr = Invoke-Api -Method PUT -Path "field/delivery-receipts/$($dr.id)" -Token $token -Body @{
            received_qty = 20
            signer_name  = 'E2E signer'
        }
    }
    $dr = Confirm-FieldDoc -Module 'delivery-receipts' -Id $dr.id -Token $token
    Assert-True ($dr.status -in @('confirmed', 'received')) "delivery-receipt status=$($dr.status)"
} else {
    Write-Ok 'delivery receipt already confirmed'
}

Write-Step '[8/9] installation + acceptance'
$ins = Get-FieldDraft -Module 'installations' -Token $token -PreferredStatuses @('planned', 'in_progress', 'draft')
if ($ins) {
    $ins = Confirm-FieldDoc -Module 'installations' -Id $ins.id -Token $token
    Assert-True ($ins.status -in @('completed', 'confirmed')) "installation status=$($ins.status)"
} else {
    Write-Ok 'no pending installation'
}

$acc = Get-FieldDraft -Module 'acceptances' -Token $token -PreferredStatuses @('draft', 'pending', 'planned')
if (-not $acc) {
    $accList = Invoke-Api -Path 'field/acceptances' -Query @{ correlation_id = $ChainCorr } -Token $token
    $acc = @($accList.items | Where-Object { $_.status -in @('draft', 'pending', 'planned') })[0]
    if (-not $acc) {
        $accDone = @($accList.items | Where-Object { $_.status -in @('passed', 'accepted', 'completed') })[0]
        if ($accDone) {
            Write-Ok "acceptance already $($accDone.status)"
            $acc = $accDone
        }
    }
}
if ($acc -and $acc.status -in @('draft', 'pending', 'planned')) {
    $acc = Confirm-FieldDoc -Module 'acceptances' -Id $acc.id -Token $token
}
Assert-True ($null -ne $acc) 'acceptance record found'
Assert-True ($acc.status -in @('passed', 'accepted', 'completed')) "acceptance status=$($acc.status)"

Write-Step '[9/10] sales order confirm'
$customerId = '40000000-0000-0000-0000-000000000001'
$productId = '20000000-0000-0000-0000-000000000001'
$soList = Invoke-Api -Path 'logistics/sales-orders' -Query @{ correlation_id = $ChainCorr } -Token $token
$so = @($soList.items)[0]
if (-not $so) {
    $so = Invoke-Api -Method POST -Path 'logistics/sales-orders' -Token $token -Body @{
        customer_id = $customerId
        project_id = 'a0000001-0000-0000-0000-000000000001'
        batch_id = $ChainBatch
        correlation_id = $ChainCorr
        items = @(@{ product_id = $productId; quantity = 2; unit_price = 999.9 })
    }
    Write-Ok "created sales order $($so.order_no)"
}
if ($so.status -eq 'draft') {
    $so = Invoke-Api -Method POST -Path "logistics/sales-orders/$($so.id)/confirm" -Token $token
    Write-Ok "sales order confirmed"
}

Write-Step '[10/10] assets'
Start-Sleep -Milliseconds 300
$assets = Invoke-Api -Path 'field/assets' -Query @{ correlation_id = $ChainCorr } -Token $token
Assert-True ($assets.total -ge 1) "assets=$($assets.total)"

$batch = Invoke-Api -Path "projects/batches/$ChainBatch" -Token $token
Write-Ok "batch stage=$($batch.current_stage) lifecycle=$($batch.lifecycle)"

$linksFinal = Invoke-Api -Path 'traceability/links' -Query @{ correlation_id = $ChainCorr } -Token $token
$stages = @($linksFinal.links | ForEach-Object { $_.stage } | Select-Object -Unique)
Write-Ok "link stages: $($stages -join ', ')"

Write-Host "`nE2E full chain passed`n" -ForegroundColor Green
