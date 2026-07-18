<#
.SYNOPSIS
  创建 BOM 安全沙箱库 manufacturing_sandbox,并应用所有 001~032 迁移。

.DESCRIPTION
  - 默认从 .env 读取 DB 主库连接信息
  - 在同一 MySQL 实例上 CREATE DATABASE IF NOT EXISTS manufacturing_sandbox
  - 按顺序执行 migrations/001_*.sql ~ 032_*.sql
  - 不影响主库数据

.EXAMPLE
  pwsh ./create_sandbox_db.ps1
  pwsh ./create_sandbox_db.ps1 -DropExisting
#>
param(
  [switch]$DropExisting
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSCommandPath
Set-Location "$root\.."

# 1) 加载 .env
$envFile = Join-Path $root "..\.env"
if (-not (Test-Path $envFile)) { throw ".env not found: $envFile" }
Get-Content $envFile | ForEach-Object {
  if ($_ -match "^\s*#") { return }
  if ($_ -match "^\s*([A-Z0-9_]+)\s*=\s*(.*)$") {
    $name = $matches[1]; $val = $matches[2].Trim('"',"'")
    if (-not [System.Environment]::GetEnvironmentVariable($name)) {
      [System.Environment]::SetEnvironmentVariable($name, $val, "Process")
    }
  }
}

$mysql  = $env:MYSQL_BIN
if (-not $mysql) { $mysql = "mysql" }
$dbHost = $env:DB_HOST; if (-not $dbHost) { $dbHost = "localhost" }
$dbPort = $env:DB_PORT; if (-not $dbPort) { $dbPort = "3306" }
$dbUser = $env:DB_USER; if (-not $dbUser) { $dbUser = "root" }
$dbPass = $env:DB_PASSWORD
if (-not $dbPass) { throw "DB_PASSWORD 未配置" }
$mainDb = $env:DB_NAME; if (-not $mainDb) { $mainDb = "manufacturing" }
$sandboxDb = "manufacturing_sandbox"

$cred = "-u$dbUser -p$dbPass -h$dbHost -P$dbPort"
Write-Host ">>> [$dbHost:$dbPort] 创建沙箱库 $sandboxDb" -ForegroundColor Cyan

# 2) 沙箱库
if ($DropExisting) {
  Write-Host "  DropExisting=true, 删除并重建 $sandboxDb" -ForegroundColor Yellow
  & $mysql $cred -e "DROP DATABASE IF EXISTS `$sandboxDb;" 2>&1 | Out-Null
}
& $mysql $cred -e "CREATE DATABASE IF NOT EXISTS ``$sandboxDb`` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;" 2>&1 | Out-Null

# 3) 应用迁移
$migDir = Join-Path $root "database\migrations"
$files = Get-ChildItem $migDir -Filter "0*.sql" | Sort-Object Name
foreach ($f in $files) {
  Write-Host "  -> $($f.Name)" -ForegroundColor Gray
  $sql = Get-Content $f.FullName -Raw
  # 替换 DB_NAME 占位(若存在)
  $sql = $sql -replace "\{\{DB_NAME\}\}", $sandboxDb
  $sql | & $mysql $cred "$sandboxDb" 2>&1 | ForEach-Object { Write-Host "     $_" -ForegroundColor DarkYellow }
}

# 4) 单独应用 032(因为它是本批次新增,顺序在最后)
$last = Join-Path $migDir "032_bom_guard_schema.sql"
if (Test-Path $last) {
  Write-Host "  -> 032_bom_guard_schema.sql" -ForegroundColor Gray
  Get-Content $last -Raw | & $mysql $cred "$sandboxDb" 2>&1 | ForEach-Object { Write-Host "     $_" -ForegroundColor DarkYellow }
}

# 4) 验证
Write-Host ">>> 验证 6 张新表" -ForegroundColor Cyan
$tables = "bom_guard_pre_snapshots", "bom_guard_operation_logs", "bom_guard_approval_requests",
          "bom_guard_approval_steps", "bom_guard_sandbox_sessions", "bom_guard_risk_rules"
foreach ($t in $tables) {
  $exists = & $mysql $cred -N -B -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$sandboxDb' AND table_name='$t';" 2>&1
  if ($exists -eq "1") { Write-Host "  [OK]  $t" -ForegroundColor Green }
  else { Write-Host "  [ERR] $t 不存在" -ForegroundColor Red }
}

Write-Host ">>> 沙箱库 $sandboxDb 就绪 ✅" -ForegroundColor Green
