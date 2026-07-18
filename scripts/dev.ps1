# 智造系统 Windows 开发脚本（无需 make）
param(
    [Parameter(Position = 0)]
    [ValidateSet('infra', 'migrate', 'go', 'vue', 'react', 'angular', 'all', 'e2e', 'e2e-real', 'stop', 'help')]
    [string]$Command = 'help'
)

$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root

function Show-Help {
    Write-Host "用法: .\scripts\dev.ps1 <command>"
    Write-Host "  infra   - 启动 Docker (MySQL/Redis/Kafka/MinIO)"
    Write-Host "  migrate - 运行数据库迁移与种子数据"
    Write-Host "  go      - 启动 Go 后端 (15055)"
    Write-Host "  vue     - 启动 Vue 管理端 (15057)"
    Write-Host "  react   - 启动 React 数据大屏 (3001)"
    Write-Host "  angular - 启动 Angular 流程配置中心 (4200)"
    Write-Host "  all     - 依次提示启动 infra → migrate → go → vue"
    Write-Host "  e2e     - 运行 API 冒烟测试（-Full 完整九步链路，需后端已启动）"
    Write-Host "  e2e-real - Playwright 真实后端 UI E2E（需 Docker/MySQL，自动 migrate + API）"
    Write-Host "  stop    - 停止 Docker 基础设施"
    Write-Host ""
    Write-Host "测试 (frontend-vue 目录):"
    Write-Host "  npm run test:unit      - Vitest 单元/Demo 测试"
    Write-Host "  npm run test:e2e:demo  - Playwright Demo 模式（无后端）"
    Write-Host "  npm run test:e2e:real  - Playwright 真实后端 UI E2E"
    Write-Host ""
    Write-Host "推荐: .\scripts\dev.ps1 infra → migrate → go → vue"
    Write-Host "登录: admin / admin123"
}

function Start-JobDev {
    param([string]$Name, [string]$Dir, [string]$Cmd)
    Write-Host "启动 $Name ..."
    Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$Root\$Dir'; $Cmd" -WindowStyle Normal
}

switch ($Command) {
    'infra' {
        docker compose -f deploy/docker-compose.dev.yml up -d
        Write-Host "等待 MySQL 就绪..."
        Start-Sleep -Seconds 8
    }
    'migrate' {
        if (-not (Test-Path .env)) { Copy-Item .env.example .env }
        $env:Path = "C:\Program Files\Go\bin;" + $env:Path
        Push-Location backend-go
        go run ./cmd/migrate up
        Pop-Location
    }
    'go' {
        if (-not (Test-Path .env)) { Copy-Item .env.example .env }
        $env:Path = "C:\Program Files\Go\bin;" + $env:Path
        Push-Location backend-go
        go run ./cmd/server
        Pop-Location
    }
    'vue' {
        Push-Location frontend-vue
        npm run dev
        Pop-Location
    }
    'react' {
        Push-Location frontend-react
        npm run dev
        Pop-Location
    }
    'angular' {
        Push-Location frontend-angular
        npm start
        Pop-Location
    }
    'all' {
        Write-Host "1/4 启动基础设施..." -ForegroundColor Cyan
        docker compose -f deploy/docker-compose.dev.yml up -d
        Start-Sleep -Seconds 10
        Write-Host "2/4 迁移数据库..." -ForegroundColor Cyan
        if (-not (Test-Path .env)) { Copy-Item .env.example .env }
        Push-Location backend-go
        go run ./cmd/migrate up
        Pop-Location
        Write-Host "3/4 启动 Go 后端..." -ForegroundColor Cyan
        Start-JobDev -Name 'Go API' -Dir 'backend-go' -Cmd 'go run ./cmd/server'
        Start-Sleep -Seconds 3
        Write-Host "4/4 启动 Vue..." -ForegroundColor Cyan
        Start-JobDev -Name 'Vue' -Dir 'frontend-vue' -Cmd 'npm run dev'
        Write-Host ""
        Write-Host "已启动: http://localhost:3000  账号 admin / admin123" -ForegroundColor Green
    }
    'e2e' {
        & "$Root\scripts\e2e-chain.ps1" @args
    }
    'e2e-real' {
        Push-Location frontend-vue
        $env:E2E_REAL_BACKEND = '1'
        npm run test:e2e:real
        Pop-Location
    }
    'stop' {
        docker compose -f deploy/docker-compose.dev.yml down
    }
    default { Show-Help }
}
