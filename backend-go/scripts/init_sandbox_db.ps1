# init_sandbox_db.ps1 — 一键创建 BOM 安全沙箱库并执行迁移
# 用法: pwsh -File scripts/init_sandbox_db.ps1
# 前提: MySQL 服务运行中,root 密码与 .env 一致
$ErrorActionPreference = "Stop"

# 读取 .env
$envContent = Get-Content "$PSScriptRoot\..\.env"
$envMap = @{}
foreach ($line in $envContent) {
    if ($line -match '^\s*([^#=]+)=(.*)$') {
        $envMap[$matches[1].Trim()] = $matches[2].Trim()
    }
}

$dbUser = $envMap['DB_USER']
$dbPassword = $envMap['DB_PASSWORD']
$dbHost = $envMap['DB_HOST']
$dbPort = $envMap['DB_PORT']
$sandboxDb = 'manufacturing_sandbox'

Write-Host "[1/3] 创建沙箱库: $sandboxDb" -ForegroundColor Cyan
mysql -h"$dbHost" -P"$dbPort" -u"$dbUser" -p"$dbPassword" -e "CREATE DATABASE IF NOT EXISTS $sandboxDb CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
if ($LASTEXITCODE -ne 0) { Write-Host "创建沙箱库失败" -ForegroundColor Red; exit 1 }

Write-Host "[2/3] 执行迁移 032 (bom_guard_schema)" -ForegroundColor Cyan
$migrationFile = "$PSScriptRoot\..\database\migrations\032_bom_guard_schema.sql"
Get-Content $migrationFile | mysql -h"$dbHost" -P"$dbPort" -u"$dbUser" -p"$dbPassword" $sandboxDb
if ($LASTEXITCODE -ne 0) { Write-Host "执行迁移 032 失败" -ForegroundColor Red; exit 1 }

Write-Host "[3/3] 执行迁移 038 (fix table names + risk rules)" -ForegroundColor Cyan
$fixFile = "$PSScriptRoot\..\database\migrations\038_fix_bom_guard_table_names.sql"
Get-Content $fixFile | mysql -h"$dbHost" -P"$dbPort" -u"$dbUser" -p"$dbPassword" $sandboxDb
if ($LASTEXITCODE -ne 0) { Write-Host "执行迁移 038 失败" -ForegroundColor Red; exit 1 }

Write-Host ""
Write-Host "沙箱库初始化完成!" -ForegroundColor Green
Write-Host "  数据库: $sandboxDb"
Write-Host "  DSN:    $($envMap['BOM_SANDBOX_DSN'])"
Write-Host ""
Write-Host "验证:"
Write-Host "  GET /api/v1/bom-guard/admin/sandbox-stats"
Write-Host "  预期: healthy=true, sandbox_set=true, 6张 bom_guard_* 表"
