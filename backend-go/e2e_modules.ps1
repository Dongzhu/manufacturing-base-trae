$ErrorActionPreference = "Continue"
$base = "http://localhost:15055"

$WarningPreference = "SilentlyContinue"
$ProgressPreference = "SilentlyContinue"

# 登录获取 token
$body = '{"username":"admin","password":"123456"}'
try {
  $res = Invoke-RestMethod -Uri "$base/api/v1/auth/login" -Method Post -ContentType "application/json" -Body $body -TimeoutSec 10
  $token = $res.data.access_token
  Write-Output "Token Length: $($token.Length)"
} catch {
  Write-Output "Login FAILED: $($_.Exception.Message)"
  exit 1
}

$headers = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }

# 修正后的实际路由
$moduleTests = @(
  @{ Module="auth-me";                Method="GET";  Path="/api/v1/auth/me"; Expect=200 },
  @{ Module="auth-users";             Method="GET";  Path="/api/v1/auth/users?page=1&page_size=5"; Expect=200 },
  @{ Module="auth-roles";             Method="GET";  Path="/api/v1/auth/roles?page=1&page_size=5"; Expect=200 },
  @{ Module="settings";               Method="GET";  Path="/api/v1/settings"; Expect=200 },
  @{ Module="config-all";             Method="GET";  Path="/api/v1/config/all"; Expect=200 },
  @{ Module="config-nav";             Method="GET";  Path="/api/v1/config/navigation"; Expect=200 },
  @{ Module="config-field-modules";   Method="GET";  Path="/api/v1/config/field-modules"; Expect=200 },
  @{ Module="config-capabilities";    Method="GET";  Path="/api/v1/config/capabilities"; Expect=200 },
  @{ Module="dashboard-summary";      Method="GET";  Path="/api/v1/dashboard/summary"; Expect=200 },
  @{ Module="traceability-graph";     Method="GET";  Path="/api/v1/traceability/graph"; Expect=400 },
  @{ Module="capabilities-entities";  Method="GET";  Path="/api/v1/capabilities/entities"; Expect=200 },
  @{ Module="search-global";          Method="GET";  Path="/api/v1/search/global?q=admin"; Expect=200 },
  @{ Module="search-quick";           Method="GET";  Path="/api/v1/search/quick?q=a"; Expect=200 },

  @{ Module="purchase-suppliers";     Method="GET";  Path="/api/v1/purchase/suppliers?page=1&page_size=5"; Expect=200 },
  @{ Module="purchase-materials";     Method="GET";  Path="/api/v1/purchase/materials?page=1&page_size=5"; Expect=200 },
  @{ Module="purchase-orders";        Method="GET";  Path="/api/v1/purchase/orders?page=1&page_size=5"; Expect=200 },
  @{ Module="production-products";    Method="GET";  Path="/api/v1/production/products?page=1&page_size=5"; Expect=200 },
  @{ Module="production-orders";      Method="GET";  Path="/api/v1/production/orders?page=1&page_size=5"; Expect=200 },
  @{ Module="production-boms";        Method="GET";  Path="/api/v1/production/boms?page=1&page_size=5"; Expect=200 },
  @{ Module="bom-scope-config-tpls";  Method="GET";  Path="/api/v1/bom-scope/config-templates"; Expect=200 },
  @{ Module="bom-scope-sync-rules";   Method="GET";  Path="/api/v1/bom-scope/sync-rules"; Expect=200 },
  @{ Module="bom-scope-notifications";Method="GET";  Path="/api/v1/bom-scope/notifications"; Expect=200 },
  @{ Module="bom-scope-audit-logs";   Method="GET";  Path="/api/v1/bom-scope/audit-logs"; Expect=200 },

  @{ Module="quality-inspections";    Method="GET";  Path="/api/v1/quality/inspections?page=1&page_size=5"; Expect=200 },
  @{ Module="quality-templates";      Method="GET";  Path="/api/v1/quality/templates?page=1&page_size=5"; Expect=200 },

  @{ Module="templates-list";         Method="GET";  Path="/api/v1/templates?page=1&page_size=5"; Expect=200 },
  @{ Module="template-samples";       Method="GET";  Path="/api/v1/template-samples?page=1&page_size=5"; Expect=200 },
  @{ Module="template-data-sources";  Method="GET";  Path="/api/v1/template-data-sources"; Expect=200 },
  @{ Module="entity-types";           Method="GET";  Path="/api/v1/entity-types"; Expect=200 },
  @{ Module="template-bindings";      Method="GET";  Path="/api/v1/template-bindings"; Expect=200 },

  @{ Module="contract-templates";     Method="GET";  Path="/api/v1/contract-templates"; Expect=200 },
  @{ Module="contract-templates-active";Method="GET"; Path="/api/v1/contract-templates/active"; Expect=200 },
  @{ Module="contracts";              Method="GET";  Path="/api/v1/contracts?page=1&page_size=5"; Expect=200 },
  @{ Module="contracts-summary";      Method="GET";  Path="/api/v1/contracts/summary"; Expect=200 },
  @{ Module="contract-versions";      Method="GET";  Path="/api/v1/contract-versions"; Expect=200 },
  @{ Module="contract-clauses";       Method="GET";  Path="/api/v1/contract-clauses"; Expect=200 },
  @{ Module="contract-archives";      Method="GET";  Path="/api/v1/contract-archives"; Expect=200 },
  @{ Module="invoice-templates";      Method="GET";  Path="/api/v1/invoice-templates"; Expect=200 },
  @{ Module="invoice-designs";        Method="GET";  Path="/api/v1/invoice-designs"; Expect=200 },

  @{ Module="warehouse-warehouses";   Method="GET";  Path="/api/v1/warehouse/warehouses"; Expect=200 },
  @{ Module="warehouse-inventory";    Method="GET";  Path="/api/v1/warehouse/inventory?page=1&page_size=5"; Expect=200 },
  @{ Module="warehouse-transactions"; Method="GET";  Path="/api/v1/warehouse/transactions"; Expect=200 },
  @{ Module="warehouse-outbound";     Method="GET";  Path="/api/v1/warehouse/outbound"; Expect=200 },

  @{ Module="logistics-customers";    Method="GET";  Path="/api/v1/logistics/customers?page=1&page_size=5"; Expect=200 },
  @{ Module="logistics-sales";        Method="GET";  Path="/api/v1/logistics/sales-orders?page=1&page_size=5"; Expect=200 },
  @{ Module="logistics-shipments";    Method="GET";  Path="/api/v1/logistics/shipments?page=1&page_size=5"; Expect=200 },
  @{ Module="logistics-receipts";     Method="GET";  Path="/api/v1/logistics/receipts"; Expect=200 },

  @{ Module="field-acceptance";       Method="GET";  Path="/api/v1/field/acceptance?page=1&page_size=5"; Expect=200 },
  @{ Module="field-installation";     Method="GET";  Path="/api/v1/field/installation?page=1&page_size=5"; Expect=200 },
  @{ Module="field-debug";            Method="GET";  Path="/api/v1/field/debug?page=1&page_size=5"; Expect=200 },

  @{ Module="projects";               Method="GET";  Path="/api/v1/projects?page=1&page_size=5"; Expect=200 },
  @{ Module="projects-tree";          Method="GET";  Path="/api/v1/projects/tree"; Expect=200 },
  @{ Module="projects-batches";       Method="GET";  Path="/api/v1/projects/batches"; Expect=200 },

  @{ Module="finance-invoices";       Method="GET";  Path="/api/v1/finance/invoices?page=1&page_size=5"; Expect=200 },
  @{ Module="finance-payments";       Method="GET";  Path="/api/v1/finance/payments?page=1&page_size=5"; Expect=200 },
  @{ Module="finance-cash-receipts";  Method="GET";  Path="/api/v1/finance/cash-receipts?page=1&page_size=5"; Expect=200 },
  @{ Module="finance-purchase-invoices";Method="GET";Path="/api/v1/finance/purchase-invoices"; Expect=200 },
  @{ Module="finance-red-letters";    Method="GET";  Path="/api/v1/finance/red-letters"; Expect=200 },
  @{ Module="finance-certifications"; Method="GET";  Path="/api/v1/finance/certifications"; Expect=200 },
  @{ Module="finance-customs-payments";Method="GET"; Path="/api/v1/finance/customs-payments"; Expect=200 },
  @{ Module="finance-goods-settlements";Method="GET";Path="/api/v1/finance/goods-settlements"; Expect=200 },
  @{ Module="finance-project-settlements";Method="GET";Path="/api/v1/finance/project-settlements"; Expect=200 },

  @{ Module="signatures-seals";       Method="GET";  Path="/api/v1/signatures/seals"; Expect=200 },
  @{ Module="signatures-list";        Method="GET";  Path="/api/v1/signatures/signatures"; Expect=200 },
  @{ Module="signatures-positions";   Method="GET";  Path="/api/v1/signatures/positions"; Expect=200 },

  @{ Module="recycle-bin";            Method="GET";  Path="/api/v1/recycle/bin"; Expect=200 },
  @{ Module="files-list";             Method="GET";  Path="/api/v1/files"; Expect=200 },
  @{ Module="approvals";              Method="GET";  Path="/api/v1/approvals"; Expect=200 }
)

$results = @()
$passCount = 0
$failCount = 0

foreach ($t in $moduleTests) {
  try {
    $r = Invoke-WebRequest -Uri "$base$($t.Path)" -Method $t.Method -Headers $headers -TimeoutSec 10 -UseBasicParsing
    $code = [int]$r.StatusCode
    $ok = ($code -eq $t.Expect)
    $status = if ($ok) { "OK" } else { "FAIL" }
    if ($ok) { $passCount++ } else { $failCount++ }
    $results += "$status | $($t.Module) | HTTP $code | expected $($t.Expect)"
  } catch {
    $failCount++
    $code = if ($_.Exception.Response) { [int]$_.Exception.Response.StatusCode } else { 0 }
    $msg = $_.Exception.Message -replace "`r?`n", " "
    $results += "FAIL | $($t.Module) | HTTP $code | expected $($t.Expect) | $($msg.Substring(0, [Math]::Min(120, $msg.Length)))"
  }
}

Write-Output ""
Write-Output "===== Verification Results ====="
$results | ForEach-Object { Write-Output $_ }
Write-Output ""
Write-Output "PASS: $passCount / FAIL: $failCount / TOTAL: $($moduleTests.Count)"
$rate = if ($moduleTests.Count -gt 0) { [Math]::Round($passCount / $moduleTests.Count * 100, 2) } else { 0 }
Write-Output "Pass Rate: $rate%"
