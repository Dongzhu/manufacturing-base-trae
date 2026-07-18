# DevOps System Monitor - PowerShell Version
param(
    [switch]$Dashboard,
    [switch]$Metrics,
    [switch]$Logs,
    [switch]$Health,
    [switch]$Services,
    [int]$Interval = 2,
    [switch]$Help
)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BaseDir = Split-Path -Parent $ScriptDir
$ConfigFile = Join-Path $BaseDir "config.yaml"
$LogDir = Join-Path $BaseDir "logs"
$MetricsDir = Join-Path $BaseDir "metrics"
$AlertLog = Join-Path $LogDir "alerts.log"

$script:RefreshInterval = $Interval
$script:CpuThreshold = 80
$script:MemoryThreshold = 85
$script:DiskThreshold = 90
$script:Services = @()
$script:AlertWebhook = ""

if (-not (Test-Path $LogDir)) { New-Item -ItemType Directory -Path $LogDir -Force | Out-Null }
if (-not (Test-Path $MetricsDir)) { New-Item -ItemType Directory -Path $MetricsDir -Force | Out-Null }
if (-not (Test-Path $AlertLog)) { New-Item -ItemType File -Path $AlertLog -Force | Out-Null }

function Write-ColorMessage {
    param(
        [string]$Message,
        [string]$Color = "White",
        [string]$Level = ""
    )
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    if ($Level) {
        Write-Host "[$timestamp] [$Level] $Message" -ForegroundColor $Color
    } else {
        Write-Host $Message -ForegroundColor $Color
    }
}

function Write-Info { param([string]$Message) Write-ColorMessage $Message Green "INFO" }
function Write-Warn { param([string]$Message) Write-ColorMessage $Message Yellow "WARN" }
function Write-Err { param([string]$Message) Write-ColorMessage $Message Red "ERROR" }

function Send-Alert {
    param(
        [string]$Level,
        [string]$Message
    )
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $alertEntry = "[$timestamp] [$Level] $Message"
    Add-Content -Path $AlertLog -Value $alertEntry
    
    if ($script:AlertWebhook) {
        try {
            $body = @{
                level = $Level
                message = $Message
                timestamp = $timestamp
            } | ConvertTo-Json
            Invoke-RestMethod -Uri $script:AlertWebhook -Method Post -Body $body -ContentType "application/json" -ErrorAction SilentlyContinue | Out-Null
        } catch {}
    }
    
    if ($Level -eq "CRITICAL") {
        [Console]::Beep(1000, 500)
    }
}

function Get-CpuUsage {
    try {
        $cpu = Get-Counter '\Processor(_Total)\% Processor Time' -SampleInterval 1 -MaxSamples 1 -ErrorAction Stop
        return [math]::Round($cpu.CounterSamples.CookedValue, 2)
    } catch {
        try {
            $os = Get-WmiObject Win32_OperatingSystem
            $cpuLoad = (Get-WmiObject Win32_Processor | Measure-Object -Property LoadPercentage -Average).Average
            return [math]::Round($cpuLoad, 2)
        } catch {
            return 0
        }
    }
}

function Get-MemoryUsage {
    try {
        $os = Get-CimInstance Win32_OperatingSystem
        $totalMemory = $os.TotalVisibleMemorySize
        $freeMemory = $os.FreePhysicalMemory
        $usedMemory = $totalMemory - $freeMemory
        return [math]::Round(($usedMemory / $totalMemory) * 100, 2)
    } catch {
        return 0
    }
}

function Get-DiskUsage {
    param([string]$Drive = "C")
    try {
        $disk = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='$Drive`:'"
        if ($disk) {
            $totalSpace = $disk.Size
            $freeSpace = $disk.FreeSpace
            $usedSpace = $totalSpace - $freeSpace
            return [math]::Round(($usedSpace / $totalSpace) * 100, 2)
        }
        return 0
    } catch {
        return 0
    }
}

function Get-NetworkStats {
    try {
        $adapters = Get-CimInstance Win32_PerfFormattedData_Tcpip_NetworkInterface -ErrorAction Stop
        $totalBytesSent = 0
        $totalBytesReceived = 0
        foreach ($adapter in $adapters) {
            $totalBytesSent += $adapter.BytesSentPersec
            $totalBytesReceived += $adapter.BytesReceivedPersec
        }
        return @{
            SentMB = [math]::Round($totalBytesSent / 1MB, 2)
            ReceivedMB = [math]::Round($totalBytesReceived / 1MB, 2)
        }
    } catch {
        return @{ SentMB = 0; ReceivedMB = 0 }
    }
}

function Check-ServiceStatus {
    param([string]$ServiceName)
    
    $svc = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if ($svc) {
        return $svc.Status
    }
    
    try {
        $dockerSvc = docker inspect $ServiceName 2>$null | ConvertFrom-Json
        if ($dockerSvc) {
            return $dockerSvc.State.Status
        }
    } catch {}
    
    $process = Get-Process -Name $ServiceName -ErrorAction SilentlyContinue
    if ($process) {
        return "Running"
    }
    
    return "Not Found"
}

function Check-HealthEndpoint {
    param(
        [string]$Url,
        [int]$Timeout = 5
    )
    try {
        $response = Invoke-WebRequest -Uri $Url -TimeoutSec $Timeout -UseBasicParsing -ErrorAction Stop
        if ($response.StatusCode -eq 200) {
            return "healthy"
        }
        return "unhealthy (HTTP $($response.StatusCode))"
    } catch {
        return "unhealthy (connection failed)"
    }
}

function Collect-Metrics {
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $cpu = Get-CpuUsage
    $memory = Get-MemoryUsage
    $disk = Get-DiskUsage
    $netStats = Get-NetworkStats
    $load = (Get-CimInstance Win32_Processor).LoadPercentage
    
    $metricsFile = Join-Path $MetricsDir "metrics_$(Get-Date -Format 'yyyyMMdd').csv"
    if (-not (Test-Path $metricsFile)) {
        "timestamp,cpu_percent,memory_percent,disk_percent,load_percent,net_sent_mb,net_received_mb" | Out-File -FilePath $metricsFile -Encoding utf8
    }
    
    "$timestamp,$cpu,$memory,$disk,$load,$($netStats.SentMB),$($netStats.ReceivedMB)" | Add-Content -Path $metricsFile
    
    if ($cpu -gt $script:CpuThreshold) {
        Send-Alert "WARNING" "CPU usage is ${cpu}% (threshold: ${script:CpuThreshold}%)"
    }
    if ($memory -gt $script:MemoryThreshold) {
        Send-Alert "WARNING" "Memory usage is ${memory}% (threshold: ${script:MemoryThreshold}%)"
    }
    if ($disk -gt $script:DiskThreshold) {
        Send-Alert "CRITICAL" "Disk usage is ${disk}% (threshold: ${script:DiskThreshold}%)"
    }
    
    return @{
        Cpu = $cpu
        Memory = $memory
        Disk = $disk
        NetSent = $netStats.SentMB
        NetReceived = $netStats.ReceivedMB
        Load = $load
    }
}

function View-Logs {
    $logFile = Join-Path $LogDir "app.log"
    if (Test-Path $logFile) {
        Get-Content -Path $logFile -Wait -Tail 20
    } else {
        Write-Warn "No application log found. Monitoring System Event Log..."
        Get-WinEvent -LogName Application -MaxEvents 10
        Write-Host "Press Ctrl+C to return..."
        try {
            while ($true) {
                Start-Sleep -Seconds 2
            }
        } catch [System.Management.Automation.PipelineStoppedException] {}
    }
}

function Show-Dashboard {
    Clear-Host
    $metrics = Collect-Metrics
    
    Write-Host "╔══════════════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
    Write-Host "║" -ForegroundColor Cyan -NoNewline
    Write-Host "                        DEVOPS MONITORING DASHBOARD                   " -ForegroundColor White -NoNewline
    Write-Host "║" -ForegroundColor Cyan
    Write-Host "╚══════════════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
    Write-Host ""
    
    Write-Host "┌──────────────────────────────────────────────────────────────────────┐" -ForegroundColor Blue
    Write-Host "│" -ForegroundColor Blue -NoNewline
    Write-Host "                           SYSTEM RESOURCES                           " -ForegroundColor White -NoNewline
    Write-Host "│" -ForegroundColor Blue
    Write-Host "├──────────────────────────────────────────────────────────────────────┤" -ForegroundColor Blue
    
    Write-Host "│ CPU Usage:    " -ForegroundColor Blue -NoNewline
    if ($metrics.Cpu -gt $script:CpuThreshold) {
        Write-Host ("{0,6}%" -f $metrics.Cpu) -ForegroundColor Red -NoNewline
    } else {
        Write-Host ("{0,6}%" -f $metrics.Cpu) -ForegroundColor Green -NoNewline
    }
    Write-Host "                                   │" -ForegroundColor Blue
    
    Write-Host "│ Memory Usage: " -ForegroundColor Blue -NoNewline
    if ($metrics.Memory -gt $script:MemoryThreshold) {
        Write-Host ("{0,6}%" -f $metrics.Memory) -ForegroundColor Red -NoNewline
    } else {
        Write-Host ("{0,6}%" -f $metrics.Memory) -ForegroundColor Green -NoNewline
    }
    Write-Host "                                   │" -ForegroundColor Blue
    
    Write-Host "│ Disk Usage:   " -ForegroundColor Blue -NoNewline
    if ($metrics.Disk -gt $script:DiskThreshold) {
        Write-Host ("{0,6}%" -f $metrics.Disk) -ForegroundColor Red -NoNewline
    } else {
        Write-Host ("{0,6}%" -f $metrics.Disk) -ForegroundColor Green -NoNewline
    }
    Write-Host "                                   │" -ForegroundColor Blue
    
    Write-Host "│ Load:         $($metrics.Load)%" -ForegroundColor Blue -NoNewline
    Write-Host "                                                       │" -ForegroundColor Blue
    Write-Host "│ Network TX/RX: $($metrics.NetSent) / $($metrics.NetReceived) MB/s" -ForegroundColor Blue -NoNewline
    Write-Host "                          │" -ForegroundColor Blue
    Write-Host "└──────────────────────────────────────────────────────────────────────┘" -ForegroundColor Blue
    Write-Host ""
    
    if ($script:Services.Count -gt 0) {
        Write-Host "┌──────────────────────────────────────────────────────────────────────┐" -ForegroundColor Magenta
        Write-Host "│" -ForegroundColor Magenta -NoNewline
        Write-Host "                           SERVICE STATUS                            " -ForegroundColor White -NoNewline
        Write-Host "│" -ForegroundColor Magenta
        Write-Host "├──────────────────────────────────────────────────────────────────────┤" -ForegroundColor Magenta
        
        foreach ($svc in $script:Services) {
            $status = Check-ServiceStatus $svc
            Write-Host "│ " -ForegroundColor Magenta -NoNewline
            Write-Host ("{0,-40} " -f $svc) -NoNewline
            if ($status -eq "Running" -or $status -eq "running") {
                Write-Host "[RUNNING]" -ForegroundColor Green -NoNewline
            } else {
                Write-Host "[$($status.ToUpper())]" -ForegroundColor Red -NoNewline
                Send-Alert "CRITICAL" "Service $svc is $status"
            }
            Write-Host "                            │" -ForegroundColor Magenta
        }
        Write-Host "└──────────────────────────────────────────────────────────────────────┘" -ForegroundColor Magenta
        Write-Host ""
    }
    
    Write-Host "┌──────────────────────────────────────────────────────────────────────┐" -ForegroundColor Yellow
    Write-Host "│" -ForegroundColor Yellow -NoNewline
    Write-Host "                           MENU OPTIONS                              " -ForegroundColor White -NoNewline
    Write-Host "│" -ForegroundColor Yellow
    Write-Host "├──────────────────────────────────────────────────────────────────────┤" -ForegroundColor Yellow
    Write-Host "│ [r] Refresh Dashboard  [l] View Logs  [s] Service Status  [q] Quit  │" -ForegroundColor Yellow
    Write-Host "│ [c] Configure Alerts   [h] Health Check  [m] View Metrics          │" -ForegroundColor Yellow
    Write-Host "└──────────────────────────────────────────────────────────────────────┘" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Last updated: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Cyan
}

function Run-HealthCheck {
    Write-Host "Running health checks..." -ForegroundColor Cyan
    Write-Host ""
    
    Write-Host "System Health:" -ForegroundColor Blue
    $cpu = Get-CpuUsage
    $memory = Get-MemoryUsage
    $disk = Get-DiskUsage
    Write-Host "  CPU: $cpu%"
    Write-Host "  Memory: $memory%"
    Write-Host "  Disk: $disk%"
    Write-Host ""
    
    Write-Host "Service Health:" -ForegroundColor Blue
    foreach ($svc in $script:Services) {
        $status = Check-ServiceStatus $svc
        Write-Host "  $svc: $status"
    }
    Write-Host ""
    
    Write-Host "Port Checks:" -ForegroundColor Blue
    $commonPorts = @(80, 443, 8000, 8080, 3000, 5432, 6379)
    foreach ($port in $commonPorts) {
        $listener = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue
        if ($listener) {
            Write-Host "  Port $port: " -NoNewline
            Write-Host "OPEN" -ForegroundColor Green
        } else {
            Write-Host "  Port $port: " -NoNewline
            Write-Host "CLOSED" -ForegroundColor Yellow
        }
    }
}

function View-Metrics {
    $metricsFile = Join-Path $MetricsDir "metrics_$(Get-Date -Format 'yyyyMMdd').csv"
    if (Test-Path $metricsFile) {
        Write-Host "Today's Metrics (last 20 entries):" -ForegroundColor Cyan
        Write-Host ""
        Import-Csv $metricsFile | Select-Object -Last 20 | Format-Table -AutoSize
    } else {
        Write-Warn "No metrics collected yet."
    }
}

function Configure-Alerts {
    Write-Host "Alert Configuration" -ForegroundColor Cyan
    Write-Host ""
    
    $input = Read-Host "CPU threshold [%] (current: $($script:CpuThreshold))"
    if ($input) { $script:CpuThreshold = [int]$input }
    
    $input = Read-Host "Memory threshold [%] (current: $($script:MemoryThreshold))"
    if ($input) { $script:MemoryThreshold = [int]$input }
    
    $input = Read-Host "Disk threshold [%] (current: $($script:DiskThreshold))"
    if ($input) { $script:DiskThreshold = [int]$input }
    
    $input = Read-Host "Alert webhook URL (current: $($script:AlertWebhook))"
    if ($input) { $script:AlertWebhook = $input }
    
    Write-Host "Alert configuration updated." -ForegroundColor Green
}

function Load-Config {
    if (Test-Path $ConfigFile) {
        Write-Info "Loading configuration from $ConfigFile"
        try {
            $yamlContent = Get-Content $ConfigFile -Raw -ErrorAction SilentlyContinue
            if ($yamlContent -match 'interval:\s*(\d+)') {
                $script:RefreshInterval = [int]$matches[1]
            }
            if ($yamlContent -match 'cpu:\s*(\d+)') {
                $script:CpuThreshold = [int]$matches[1]
            }
            if ($yamlContent -match 'memory:\s*(\d+)') {
                $script:MemoryThreshold = [int]$matches[1]
            }
            if ($yamlContent -match 'disk:\s*(\d+)') {
                $script:DiskThreshold = [int]$matches[1]
            }
            if ($yamlContent -match 'alert_webhook:\s*["'']?(https?://[^"'']+)["'']?') {
                $script:AlertWebhook = $matches[1]
            }
        } catch {
            Write-Warn "Failed to parse config file, using defaults"
        }
    }
}

function Show-Help {
    Write-Host "DevOps System Monitor - PowerShell Version" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Usage: .\monitor.ps1 [OPTIONS]"
    Write-Host ""
    Write-Host "Options:"
    Write-Host "  -Dashboard         Start interactive dashboard (default)"
    Write-Host "  -Metrics           Collect metrics once and exit"
    Write-Host "  -Logs              View live logs"
    Write-Host "  -Health            Run health check"
    Write-Host "  -Services          Check service status"
    Write-Host "  -Interval N        Set refresh interval in seconds (default: 2)"
    Write-Host "  -Help              Show this help message"
    Write-Host ""
}

function Main {
    if ($Help) {
        Show-Help
        return
    }
    
    Load-Config
    
    if ($Metrics) {
        $metrics = Collect-Metrics
        Write-Host "=== System Metrics ==="
        Write-Host "CPU: $($metrics.Cpu)%"
        Write-Host "Memory: $($metrics.Memory)%"
        Write-Host "Disk: $($metrics.Disk)%"
        Write-Host "Load: $($metrics.Load)%"
        Write-Host "Network TX/RX: $($metrics.NetSent) / $($metrics.NetReceived) MB/s"
        return
    }
    
    if ($Logs) {
        View-Logs
        return
    }
    
    if ($Health) {
        Run-HealthCheck
        return
    }
    
    if ($Services) {
        Write-Host "Service Status:" -ForegroundColor Cyan
        foreach ($svc in $script:Services) {
            $status = Check-ServiceStatus $svc
            Write-Host "  $svc: $status"
        }
        if ($script:Services.Count -eq 0) {
            Write-Host "  No services configured."
        }
        return
    }
    
    Write-Info "Starting monitoring dashboard (refresh interval: ${script:RefreshInterval}s)"
    while ($true) {
        Show-Dashboard
        Write-Host ""
        Write-Host "Press a key: (r)efresh, (l)ogs, (s)tatus, (h)ealth, (m)etrics, (c)onfigure, (q)uit" -ForegroundColor Gray
        
        $key = $null
        try {
            if ([Console]::KeyAvailable) {
                $key = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown").Character
            }
        } catch {}
        
        switch -Regex ($key) {
            'q|Q' {
                Write-Host "Goodbye!" -ForegroundColor Green
                return
            }
            'l|L' {
                Write-Host "Viewing logs (Ctrl+C to return)..." -ForegroundColor Cyan
                try {
                    View-Logs
                } catch {
                    Write-Warn "Log viewing interrupted"
                }
            }
            's|S' {
                Run-HealthCheck
                Read-Host "Press Enter to continue"
            }
            'c|C' {
                Configure-Alerts
                Read-Host "Press Enter to continue"
            }
            'h|H' {
                Run-HealthCheck
                Read-Host "Press Enter to continue"
            }
            'm|M' {
                View-Metrics
                Read-Host "Press Enter to continue"
            }
            default {
                Start-Sleep -Seconds $script:RefreshInterval
            }
        }
    }
}

Main
