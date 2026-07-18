# BOM Studio v4.2 End-to-End test - validate full field persistence
# Scope: spec / drawing_no / workstation / setup_minutes / supplier_id / cable_length etc.
$ErrorActionPreference = "Stop"
$BASE = "http://localhost:15055/api/v1"

# 1. Login
$loginBody = @{username="admin";password="admin123"} | ConvertTo-Json
$login = Invoke-RestMethod -Method POST -Uri "$BASE/auth/login" -ContentType "application/json" -Body $loginBody
$token = $login.data.access_token
$headers = @{Authorization = "Bearer $token"}

# 2. Get materials
$mats = Invoke-RestMethod -Method GET -Uri "$BASE/purchase/materials?page=1&page_size=3" -Headers $headers
$matA = $mats.data.items[0]
$matB = $mats.data.items[1]
$matC = $mats.data.items[2]
Write-Host "Materials: A=$($matA.id) B=$($matB.id) C=$($matC.id)"

# 3. Build BOM create request (with all extended fields)
$productId = "PROD-001"
$body = @{
    product_id     = $productId
    version        = "4.2.test.$((Get-Date).ToString('HHmmssfff'))"
    is_active      = $false
    remark         = "BOM Studio v4.2 full field E2E test"
    items = @(
        @{
            material_id       = $matA.id
            quantity          = 2
            unit              = "KG"
            spec              = "T300-BOM-override-spec"
            level             = 4
            position_no       = "P-001"
            sort_order        = 1
            is_key_part       = $true
            process_stage     = "Machining"
            sub_process       = "Rough"
            workstation       = "WS-01"
            operation_seq     = 10
            setup_minutes     = 5.5
            run_minutes       = 12.0
            labor_minutes     = 17.5
            tooling_code      = "T-2024-001"
            scrap_rate        = 2.5
            construction_scrap_rate = 1.0
            unit_price        = 199.99
            unit_price_quoted = 215.50
            make_or_buy       = "make"
            material_type     = "raw"
            drawing_no        = "DWG-2024-001"
            material_version  = "1.2"
            item_type         = "part"
            item_no           = "I-001"
            is_virtual        = $false
            is_auxiliary      = $false
            is_critical       = $true
            lead_time_days    = 7
            installation_point = "Bay-A"
            point_code        = "PT-A001"
            cable_length      = 3.5
            cable_spec        = "AWG24-3C"
            custom_fields     = @{vendor = "ACME"; certification = "ISO9001"}
            model_3d          = @{type = "box"; w = 1.0; h = 0.5; d = 0.5}
            remark            = "First item: all fields"
        },
        @{
            material_id       = $matB.id
            quantity          = 4
            unit              = "PCS"
            spec              = $matB.spec
            level             = 4
            position_no       = "P-002"
            sort_order        = 2
            is_key_part       = $false
            process_stage     = "Assembly"
            sub_process       = "Final"
            workstation       = "WS-02"
            operation_seq     = 20
            setup_minutes     = 3.0
            run_minutes       = 8.0
            labor_minutes     = 11.0
            tooling_code      = "T-2024-002"
            scrap_rate        = 1.5
            construction_scrap_rate = 0.5
            unit_price        = 88.88
            unit_price_quoted = 95.00
            make_or_buy       = "buy"
            material_type     = "purchased_part"
            drawing_no        = "DWG-2024-002"
            material_version  = "1.0"
            item_type         = "assembly"
            item_no           = "I-002"
            is_virtual        = $false
            is_auxiliary      = $true
            is_critical       = $false
            lead_time_days    = 14
            custom_fields     = @{supplier = "VendorB"; batch = "B2024-07"}
            remark            = "Second item: all fields"
        }
    )
    subsystems = @(
        @{code = "MECH"; name = "Mech subsystem"; sort_order = 1; remark = "Machined parts"},
        @{code = "ELEC"; name = "Elec subsystem"; sort_order = 2; remark = "Wire harness + PCB"}
    )
} | ConvertTo-Json -Depth 10

Write-Host "`n===== Create BOM (with all extended fields) ====="
$create = Invoke-RestMethod -Method POST -Uri "$BASE/production/boms" -Headers $headers -ContentType "application/json" -Body $body
$bomId = $create.data.id
Write-Host "BOM ID: $bomId"
Write-Host "Items Count: $($create.data.items.Count)"

# 4. Validate returned fields
$item0 = $create.data.items[0]
$item1 = $create.data.items[1]
Write-Host "`n===== Field Validation ====="
$checks = @(
    @{Name="item0.spec";                Actual=$item0.spec;                Expected="T300-BOM-override-spec"},
    @{Name="item0.drawing_no";          Actual=$item0.drawing_no;          Expected="DWG-2024-001"},
    @{Name="item0.material_version";    Actual=$item0.material_version;    Expected="1.2"},
    @{Name="item0.workstation";         Actual=$item0.workstation;         Expected="WS-01"},
    @{Name="item0.operation_seq";       Actual=$item0.operation_seq;       Expected=10},
    @{Name="item0.setup_minutes";       Actual=$item0.setup_minutes;       Expected=5.5},
    @{Name="item0.run_minutes";         Actual=$item0.run_minutes;         Expected=12.0},
    @{Name="item0.labor_minutes";       Actual=$item0.labor_minutes;       Expected=17.5},
    @{Name="item0.tooling_code";        Actual=$item0.tooling_code;        Expected="T-2024-001"},
    @{Name="item0.scrap_rate";          Actual=$item0.scrap_rate;          Expected=2.5},
    @{Name="item0.construction_scrap_rate"; Actual=$item0.construction_scrap_rate; Expected=1.0},
    @{Name="item0.unit_price";          Actual=$item0.unit_price;          Expected=199.99},
    @{Name="item0.unit_price_quoted";   Actual=$item0.unit_price_quoted;   Expected=215.50},
    @{Name="item0.make_or_buy";         Actual=$item0.make_or_buy;         Expected="make"},
    @{Name="item0.material_type";       Actual=$item0.material_type;       Expected="raw"},
    @{Name="item0.item_type";           Actual=$item0.item_type;           Expected="part"},
    @{Name="item0.item_no";             Actual=$item0.item_no;             Expected="I-001"},
    @{Name="item0.is_critical";         Actual=$item0.is_critical;         Expected=$true},
    @{Name="item0.is_key_part";         Actual=$item0.is_key_part;         Expected=$true},
    @{Name="item0.lead_time_days";      Actual=$item0.lead_time_days;      Expected=7},
    @{Name="item0.installation_point";  Actual=$item0.installation_point;  Expected="Bay-A"},
    @{Name="item0.point_code";          Actual=$item0.point_code;          Expected="PT-A001"},
    @{Name="item0.cable_length";        Actual=$item0.cable_length;        Expected=3.5},
    @{Name="item0.cable_spec";          Actual=$item0.cable_spec;          Expected="AWG24-3C"},
    @{Name="item1.spec";                Actual=$item1.spec;                Expected="AWG24"},
    @{Name="item1.workstation";         Actual=$item1.workstation;         Expected="WS-02"},
    @{Name="item1.is_auxiliary";        Actual=$item1.is_auxiliary;        Expected=$true},
    @{Name="item1.make_or_buy";         Actual=$item1.make_or_buy;         Expected="buy"}
)

$pass = 0
$fail = 0
foreach ($c in $checks) {
    $actual = [string]$c.Actual
    $expected = [string]$c.Expected
    if ($actual -eq $expected) {
        $pass++
        Write-Host "  [PASS] $($c.Name) = $actual"
    } else {
        $fail++
        Write-Host "  [FAIL] $($c.Name) expected=$expected actual=$actual"
    }
}

# 5. Validate custom_fields / model_3d
Write-Host "`n===== JSON Field Validation ====="
$cf0 = $item0.custom_fields | ConvertFrom-Json
$md0 = $item0.model_3d | ConvertFrom-Json
if ($cf0.vendor -eq "ACME" -and $cf0.certification -eq "ISO9001") {
    Write-Host "  [PASS] item0.custom_fields.vendor/certification"
    $pass++
} else {
    Write-Host "  [FAIL] item0.custom_fields: $($item0.custom_fields)"
    $fail++
}
if ($md0.type -eq "box" -and $md0.w -eq "1.0") {
    Write-Host "  [PASS] item0.model_3d.type/w"
    $pass++
} else {
    Write-Host "  [FAIL] item0.model_3d: $($item0.model_3d)"
    $fail++
}

# 6. Reload via API GET and verify DB persistence
Write-Host "`n===== DB Persistence Validation (via API GET) ====="
$reload = Invoke-RestMethod -Method GET -Uri "$BASE/production/boms/$bomId" -Headers $headers
$reloadedItem0 = $reload.data.items[0]
$reloadedItem1 = $reload.data.items[1]
$reloadChecks = @(
    @{Name="reload.spec";              Actual=$reloadedItem0.spec;              Expected="T300-BOM-override-spec"},
    @{Name="reload.drawing_no";        Actual=$reloadedItem0.drawing_no;        Expected="DWG-2024-001"},
    @{Name="reload.workstation";       Actual=$reloadedItem0.workstation;       Expected="WS-01"},
    @{Name="reload.setup_minutes";     Actual=$reloadedItem0.setup_minutes;     Expected=5.5},
    @{Name="reload.unit_price";        Actual=$reloadedItem0.unit_price;        Expected=199.99},
    @{Name="reload.cable_length";      Actual=$reloadedItem0.cable_length;      Expected=3.5},
    @{Name="reload.cable_spec";        Actual=$reloadedItem0.cable_spec;        Expected="AWG24-3C"},
    @{Name="reload.item1.spec";        Actual=$reloadedItem1.spec;              Expected="AWG24"},
    @{Name="reload.item1.is_auxiliary";Actual=$reloadedItem1.is_auxiliary;      Expected=$true}
)
foreach ($c in $reloadChecks) {
    $actual = [string]$c.Actual
    $expected = [string]$c.Expected
    if ($actual -eq $expected) {
        $pass++
        Write-Host "  [PASS] $($c.Name) = $actual"
    } else {
        $fail++
        Write-Host "  [FAIL] $($c.Name) expected=$expected actual=$actual"
    }
}

# 7. Subsystems
Write-Host "`n===== Subsystem Validation ====="
if ($reload.data.subsystems.Count -eq 2) {
    Write-Host "  [PASS] subsystems.Count = 2"
    $pass++
} else {
    Write-Host "  [FAIL] subsystems.Count = $($reload.data.subsystems.Count)"
    $fail++
}

Write-Host "`n========== Summary =========="
Write-Host "Pass: $pass"
Write-Host "Fail: $fail"
Write-Host "=============================="
if ($fail -gt 0) { exit 1 } else { exit 0 }
