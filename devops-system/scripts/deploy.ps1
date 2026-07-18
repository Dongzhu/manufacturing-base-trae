# DevOps一键部署脚本 (PowerShell版本)
param(
    [Parameter(Position=0)]
    [ValidateSet("all","infra","build","start","stop","restart","update","rollback","status","logs","web","init")]
    [string]$Command = "all",
    
    [string]$Env = "dev",
    [string]$Project = "",
    [string]$Service = "",
    [string]$Tag = "",
    
    [switch]$Help
)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$DevOpsRoot = Split-Path -Parent $ScriptDir
$ProjectRoot = Split-Path -Parent $DevOpsRoot
$ConfigFile = Join-Path $DevOpsRoot "config\config.yaml"
$LogDir = Join-Path $DevOpsRoot "logs"
$DataDir = Join-Path $DevOpsRoot "data"
$BackupDir = Join-Path $DataDir "backups"
$Timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$LogFile = Join-Path $LogDir "deploy-$Timestamp.log"

if (-not (Test-Path $LogDir)) { New-Item -ItemType Directory -Path $LogDir -Force | Out-Null }
if (-not (Test-Path $DataDir)) { New-Item -ItemType Directory -Path $DataDir -Force | Out-Null }
if (-not (Test-Path $BackupDir)) { New-Item -ItemType Directory -Path $BackupDir -Force | Out-Null }

function Write-Log {
    param([string]$Message, [string]$Level = "INFO")
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $colors = @{
        "INFO" = "Cyan"
        "SUCCESS" = "Green"
        "WARN" = "Yellow"
        "ERROR" = "Red"
    }
    $logMessage = "[$timestamp] [$Level] $Message"
    Write-Host $logMessage -ForegroundColor $colors[$Level]
    Add-Content -Path $LogFile -Value $logMessage
}

function Show-Help {
    Write-Host @"
DevOps一键部署脚本 (PowerShell版本)

用法: .\deploy.ps1 [命令] [选项]

命令:
  all              完整部署（环境检查+依赖安装+构建+启动）
  infra            仅部署基础设施（MySQL/Redis/MinIO等）
  build            构建所有服务
  start            启动所有服务
  stop             停止所有服务
  restart          重启所有服务
  update           更新代码并重新部署
  rollback         回滚到上一个版本
  status           查看服务状态
  logs             查看服务日志
  web              启动运维Web系统
  init             初始化DevOps系统环境

选项:
  -Env <环境>      指定部署环境 (dev/prod)
  -Project <ID>    指定项目ID
  -Service <名称>  指定服务名称
  -Tag <标签>      指定版本标签
  -Help            显示帮助信息
"@
}

function Test-Prerequisites {
    Write-Log "检查前置依赖..." "INFO"
    $missing = $false
    
    try {
        $dockerVersion = docker --version 2>$null
        if ($LASTEXITCODE -eq 0) {
            Write-Log "Docker: $dockerVersion" "SUCCESS"
        } else {
            Write-Log "Docker 未安装" "ERROR"
            $missing = $true
        }
    } catch {
        Write-Log "Docker 未安装" "ERROR"
        $missing = $true
    }
    
    try {
        $composeVersion = docker compose version 2>$null
        if ($LASTEXITCODE -eq 0) {
            Write-Log "Docker Compose: $composeVersion" "SUCCESS"
        } else {
            Write-Log "Docker Compose 未安装" "ERROR"
            $missing = $true
        }
    } catch {
        Write-Log "Docker Compose 未安装" "ERROR"
        $missing = $true
    }
    
    try {
        $pythonVersion = python --version 2>&1
        Write-Log "Python: $pythonVersion" "SUCCESS"
    } catch {
        Write-Log "Python3 未安装" "ERROR"
        $missing = $true
    }
    
    try {
        $goVersion = go version 2>$null
        if ($LASTEXITCODE -eq 0) {
            Write-Log "Go: $goVersion" "SUCCESS"
        } else {
            Write-Log "Go 未安装（如需从源码构建Go后端需要）" "WARN"
        }
    } catch {
        Write-Log "Go 未安装（如需从源码构建Go后端需要）" "WARN"
    }
    
    try {
        $nodeVersion = node --version 2>$null
        if ($LASTEXITCODE -eq 0) {
            Write-Log "Node.js: $nodeVersion" "SUCCESS"
        } else {
            Write-Log "Node.js 未安装（如需构建前端需要）" "WARN"
        }
    } catch {
        Write-Log "Node.js 未安装（如需构建前端需要）" "WARN"
    }
    
    if ($missing) {
        Write-Log "前置依赖检查失败，请安装缺失的依赖后重试" "ERROR"
        exit 1
    }
    
    Write-Log "前置依赖检查完成" "SUCCESS"
}

function Initialize-DevOps {
    Write-Log "初始化DevOps系统..." "INFO"
    
    $requirements = Join-Path $DevOpsRoot "web\backend\requirements.txt"
    if (Test-Path $requirements) {
        Write-Log "安装Python依赖..." "INFO"
        Push-Location (Join-Path $DevOpsRoot "web\backend")
        python -m pip install -r requirements.txt
        Pop-Location
    }
    
    Write-Log "DevOps系统初始化完成" "SUCCESS"
}

function Backup-Current {
    Write-Log "备份当前版本..." "INFO"
    $backupPath = Join-Path $BackupDir "backup-$Timestamp"
    New-Item -ItemType Directory -Path $backupPath -Force | Out-Null
    
    $goBin = Join-Path $ProjectRoot "backend-go\bin"
    if (Test-Path $goBin) {
        Copy-Item -Path $goBin -Destination $backupPath -Recurse -Force
    }
    
    $vueDist = Join-Path $ProjectRoot "frontend-vue\dist"
    if (Test-Path $vueDist) {
        Copy-Item -Path $vueDist -Destination $backupPath -Recurse -Force
    }
    
    $backupPath | Out-File (Join-Path $DataDir "last_backup.txt")
    Write-Log "备份完成: $backupPath" "SUCCESS"
}

function Deploy-Infra {
    Write-Log "部署基础设施..." "INFO"
    Push-Location $ProjectRoot
    
    $composeFile = Join-Path $ProjectRoot "deploy\docker-compose.dev.yml"
    if (Test-Path $composeFile) {
        docker compose -f deploy/docker-compose.dev.yml up -d
        Write-Log "基础设施启动完成" "SUCCESS"
        
        Write-Log "等待服务健康检查..." "INFO"
        Start-Sleep -Seconds 10
        
        Write-Log "基础设施部署完成" "SUCCESS"
    } else {
        Write-Log "Docker Compose文件不存在" "ERROR"
        Pop-Location
        return
    }
    Pop-Location
}

function Build-Services {
    Write-Log "构建服务..." "INFO"
    
    $vueDir = Join-Path $ProjectRoot "frontend-vue"
    if ((Test-Path $vueDir) -and (Test-Path (Join-Path $vueDir "package.json"))) {
        Write-Log "构建Vue前端..." "INFO"
        Push-Location $vueDir
        if (-not (Test-Path (Join-Path $vueDir "node_modules"))) {
            npm install
        }
        npm run build
        Write-Log "Vue前端构建完成" "SUCCESS"
        Pop-Location
    }
    
    $goDir = Join-Path $ProjectRoot "backend-go"
    if ((Test-Path $goDir) -and (Test-Path (Join-Path $goDir "go.mod"))) {
        Write-Log "构建Go后端..." "INFO"
        Push-Location $goDir
        $binDir = Join-Path $goDir "bin"
        if (-not (Test-Path $binDir)) { New-Item -ItemType Directory -Path $binDir -Force | Out-Null }
        
        $env:GOOS = "windows"
        $env:GOARCH = "amd64"
        go build -o bin/server.exe ./cmd/server
        Write-Log "Go后端构建完成" "SUCCESS"
        Pop-Location
    }
    
    $pythonDir = Join-Path $ProjectRoot "backend-python"
    if ((Test-Path $pythonDir) -and (Test-Path (Join-Path $pythonDir "Dockerfile"))) {
        Write-Log "构建Python OCR服务镜像..." "INFO"
        Push-Location $ProjectRoot
        docker compose -f deploy/docker-compose.dev.yml build python-ocr
        Write-Log "Python OCR服务构建完成" "SUCCESS"
        Pop-Location
    }
    
    Write-Log "所有服务构建完成" "SUCCESS"
}

function Start-Services {
    Write-Log "启动所有服务..." "INFO"
    
    Deploy-Infra
    
    $goExe = Join-Path $ProjectRoot "backend-go\bin\server.exe"
    if (Test-Path $goExe) {
        Write-Log "启动Go后端服务..." "INFO"
        $goLog = Join-Path $LogDir "backend-go.log"
        $pidFile = Join-Path $DataDir "backend-go.pid"
        
        $process = Start-Process -FilePath $goExe -WorkingDirectory (Join-Path $ProjectRoot "backend-go") -RedirectStandardOutput $goLog -RedirectStandardError "$goLog.err" -PassThru -NoNewWindow
        $process.Id | Out-File $pidFile
        Write-Log "Go后端已启动 (PID: $($process.Id))" "SUCCESS"
    }
    
    Write-Log "所有服务启动完成" "SUCCESS"
    Show-Status
}

function Stop-Services {
    Write-Log "停止所有服务..." "INFO"
    
    $pidFile = Join-Path $DataDir "backend-go.pid"
    if (Test-Path $pidFile) {
        $pid = Get-Content $pidFile
        try {
            $process = Get-Process -Id $pid -ErrorAction Stop
            Stop-Process -Id $pid -Force
            Write-Log "Go后端已停止 (PID: $pid)" "SUCCESS"
        } catch {
            Write-Log "Go后端进程不存在或已停止" "WARN"
        }
        Remove-Item $pidFile -Force
    }
    
    $composeFile = Join-Path $ProjectRoot "deploy\docker-compose.dev.yml"
    if (Test-Path $composeFile) {
        Push-Location $ProjectRoot
        docker compose -f deploy/docker-compose.dev.yml down
        Write-Log "Docker服务已停止" "SUCCESS"
        Pop-Location
    }
    
    Write-Log "所有服务已停止" "SUCCESS"
}

function Restart-Services {
    Stop-Services
    Start-Sleep -Seconds 3
    Start-Services
}

function Update-Services {
    Write-Log "更新代码并重新部署..." "INFO"
    
    Backup-Current
    
    Push-Location $ProjectRoot
    if (Test-Path (Join-Path $ProjectRoot ".git")) {
        Write-Log "拉取最新代码..." "INFO"
        git pull
    }
    Pop-Location
    
    Build-Services
    Restart-Services
    
    Write-Log "更新部署完成" "SUCCESS"
}

function Invoke-Rollback {
    Write-Log "回滚到上一个版本..." "INFO"
    
    $lastBackupFile = Join-Path $DataDir "last_backup.txt"
    if (-not (Test-Path $lastBackupFile)) {
        Write-Log "没有找到备份记录" "ERROR"
        return
    }
    
    $backupPath = Get-Content $lastBackupFile
    if (-not (Test-Path $backupPath)) {
        Write-Log "备份目录不存在: $backupPath" "ERROR"
        return
    }
    
    Stop-Services
    
    $backupBin = Join-Path $backupPath "bin"
    $goBin = Join-Path $ProjectRoot "backend-go\bin"
    if ((Test-Path $backupBin) -and (Test-Path (Split-Path $goBin))) {
        if (Test-Path $goBin) { Remove-Item $goBin -Recurse -Force }
        Copy-Item -Path $backupBin -Destination (Split-Path $goBin) -Recurse -Force
        Write-Log "已恢复Go后端二进制文件" "SUCCESS"
    }
    
    $backupDist = Join-Path $backupPath "dist"
    $vueDist = Join-Path $ProjectRoot "frontend-vue\dist"
    if ((Test-Path $backupDist) -and (Test-Path (Split-Path $vueDist))) {
        if (Test-Path $vueDist) { Remove-Item $vueDist -Recurse -Force }
        Copy-Item -Path $backupDist -Destination (Split-Path $vueDist) -Recurse -Force
        Write-Log "已恢复Vue前端构建文件" "SUCCESS"
    }
    
    Start-Services
    Write-Log "回滚完成" "SUCCESS"
}

function Show-Status {
    Write-Host ""
    Write-Host "==========================================" -ForegroundColor Cyan
    Write-Host "          服务状态监控" -ForegroundColor Cyan
    Write-Host "==========================================" -ForegroundColor Cyan
    Write-Host ""
    
    Write-Host "Docker容器状态:" -ForegroundColor Yellow
    Push-Location $ProjectRoot
    docker compose -f deploy/docker-compose.dev.yml ps 2>$null
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  (无运行中的Docker容器)"
    }
    Pop-Location
    Write-Host ""
    
    Write-Host "应用服务状态:" -ForegroundColor Yellow
    $pidFile = Join-Path $DataDir "backend-go.pid"
    if (Test-Path $pidFile) {
        $pid = Get-Content $pidFile
        try {
            $process = Get-Process -Id $pid -ErrorAction Stop
            Write-Host "  Go后端: 运行中 (PID: $pid, 端口: 8088)" -ForegroundColor Green
        } catch {
            Write-Host "  Go后端: 已停止" -ForegroundColor Red
        }
    } else {
        Write-Host "  Go后端: 未启动"
    }
    Write-Host ""
    
    Write-Host "端口监听状态:" -ForegroundColor Yellow
    $ports = @(3306, 6379, 8083, 8088, 5173, 9000, 9001)
    foreach ($port in $ports) {
        $connection = Get-NetTCPConnection -LocalPort $port -ErrorAction SilentlyContinue
        if ($connection) {
            Write-Host "  端口 $port : 监听中" -ForegroundColor Green
        } else {
            Write-Host "  端口 $port : 未监听"
        }
    }
    Write-Host ""
    Write-Host "==========================================" -ForegroundColor Cyan
}

function Show-Logs {
    param([string]$SvcName)
    
    Push-Location $ProjectRoot
    
    switch -Wildcard ($SvcName) {
        {$_ -in "mysql","redis","minio","python-ocr","zookeeper","kafka"} {
            docker compose -f deploy/docker-compose.dev.yml logs -f --tail=100 $SvcName
        }
        {$_ -in "backend-go","go"} {
            $goLog = Join-Path $LogDir "backend-go.log"
            if (Test-Path $goLog) {
                Get-Content $goLog -Wait -Tail 100
            } else {
                Write-Log "Go后端日志文件不存在" "ERROR"
            }
        }
        default {
            Write-Host "可用服务: mysql, redis, minio, python-ocr, kafka, backend-go"
            docker compose -f deploy/docker-compose.dev.yml logs --tail=50
        }
    }
    Pop-Location
}

function Start-Web {
    Write-Log "启动DevOps Web运维系统..." "INFO"
    $webDir = Join-Path $DevOpsRoot "web\backend"
    Push-Location $webDir
    
    try {
        uvicorn app.main:app --host 0.0.0.0 --port 9000 --reload
    } catch {
        python -m uvicorn app.main:app --host 0.0.0.0 --port 9000 --reload
    }
    Pop-Location
}

if ($Help) {
    Show-Help
    exit 0
}

Write-Log "==========================================" "INFO"
Write-Log "  DevOps运维系统 - 部署脚本 (PowerShell)" "INFO"
Write-Log "  命令: $Command" "INFO"
Write-Log "  项目根目录: $ProjectRoot" "INFO"
Write-Log "==========================================" "INFO"
Write-Host ""

switch ($Command) {
    "all" {
        Test-Prerequisites
        Initialize-DevOps
        Backup-Current
        Build-Services
        Start-Services
    }
    "init" {
        Test-Prerequisites
        Initialize-DevOps
    }
    "infra" { Deploy-Infra }
    "build" { Build-Services }
    "start" { Start-Services }
    "stop" { Stop-Services }
    "restart" { Restart-Services }
    "update" { Update-Services }
    "rollback" { Invoke-Rollback }
    "status" { Show-Status }
    "logs" { Show-Logs $Service }
    "web" { Start-Web }
    default {
        Write-Log "未知命令: $Command" "ERROR"
        Show-Help
        exit 1
    }
}
