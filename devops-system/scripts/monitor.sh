#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE_DIR="$(dirname "$SCRIPT_DIR")"
CONFIG_FILE="${BASE_DIR}/config.yaml"
LOG_DIR="${BASE_DIR}/logs"
METRICS_DIR="${BASE_DIR}/metrics"
ALERT_LOG="${LOG_DIR}/alerts.log"
REFRESH_INTERVAL=2
CPU_THRESHOLD=80
MEMORY_THRESHOLD=85
DISK_THRESHOLD=90
SERVICES=()
ALERT_WEBHOOK=""
DASHBOARD_VIEW="all"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
MAGENTA='\033[0;35m'
CYAN='\033[0;36m'
WHITE='\033[1;37m'
NC='\033[0m'

mkdir -p "$LOG_DIR" "$METRICS_DIR"
touch "$ALERT_LOG"

log_info() {
    echo -e "${GREEN}[INFO]${NC} $(date '+%Y-%m-%d %H:%M:%S') - $*"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $(date '+%Y-%m-%d %H:%M:%S') - $*"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $(date '+%Y-%m-%d %H:%M:%S') - $*"
}

send_alert() {
    local level="$1"
    local message="$2"
    local timestamp
    timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    echo "[$timestamp] [$level] $message" >> "$ALERT_LOG"
    
    if [ -n "$ALERT_WEBHOOK" ]; then
        curl -s -X POST "$ALERT_WEBHOOK" \
            -H "Content-Type: application/json" \
            -d "{\"level\":\"$level\",\"message\":\"$message\",\"timestamp\":\"$timestamp\"" 2>/dev/null || true
    fi
    
    if [ "$level" = "CRITICAL" ]; then
        echo -e "\a"
    fi
}

get_cpu_usage() {
    if command -v top &>/dev/null; then
        top -bn1 | grep "Cpu(s)" | awk '{print $2 + $4}'
    elif command -v mpstat &>/dev/null; then
        mpstat 1 1 | awk '/Average/ {print 100 - $NF}'
    else
        awk '/cpu / {u=$2+$4; n=$5; total=u+n} END {print (u/total)*100}' /proc/stat 2>/dev/null || echo "0"
    fi
}

get_memory_usage() {
    free | awk '/Mem:/ {printf "%.2f", $3/$2 * 100}'
}

get_disk_usage() {
    df -h / | awk 'NR==2 {print $5}' | tr -d '%'
}

get_network_stats() {
    if [ -f /proc/net/dev ]; then
        awk 'NR>2 {rx+=$2; tx+=$10} END {print rx/1024/1024 " MB " tx/1024/1024 " MB"}' /proc/net/dev
    else
        echo "N/A N/A"
    fi
}

get_load_average() {
    uptime | awk -F'load average:' '{print $2}' | sed 's/^ *//'
}

check_service_status() {
    local service="$1"
    if command -v systemctl &>/dev/null && systemctl list-unit-files "$service" &>/dev/null; then
        systemctl is-active "$service" 2>/dev/null || echo "inactive"
    elif command -v docker &>/dev/null; then
        docker inspect -f '{{.State.Status}}' "$service" 2>/dev/null || echo "not_found"
    elif pgrep -f "$service" &>/dev/null; then
        echo "active"
    else
        echo "unknown"
    fi
}

check_health_endpoint() {
    local url="$1"
    local timeout="${2:-5}"
    local response
    response=$(curl -s -o /dev/null -w "%{http_code}" --connect-timeout "$timeout" "$url" 2>/dev/null)
    if [ "$response" = "200" ]; then
        echo "healthy"
    else
        echo "unhealthy (HTTP $response)"
    fi
}

collect_metrics() {
    local timestamp
    timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    local cpu
    cpu=$(get_cpu_usage)
    local memory
    memory=$(get_memory_usage)
    local disk
    disk=$(get_disk_usage)
    local load
    load=$(get_load_average)
    local net_rx net_tx
    read -r net_rx net_tx <<< "$(get_network_stats)"
    
    local metrics_file="${METRICS_DIR}/metrics_$(date '+%Y%m%d').csv"
    if [ ! -f "$metrics_file" ]; then
        echo "timestamp,cpu_percent,memory_percent,disk_percent,load_1m,load_5m,load_15m,net_rx_mb,net_tx_mb" > "$metrics_file"
    fi
    
    local load1 load5 load15
    read -r load1 load5 load15 <<< "$(echo "$load" | tr ',' ' ')"
    echo "$timestamp,$cpu,$memory,$disk,$load1,$load5,$load15,$net_rx,$net_tx" >> "$metrics_file"
    
    if (( $(echo "$cpu > $CPU_THRESHOLD" | bc -l 2>/dev/null || echo 0) )); then
        send_alert "WARNING" "CPU usage is ${cpu}% (threshold: ${CPU_THRESHOLD}%)"
    fi
    if (( $(echo "$memory > $MEMORY_THRESHOLD" | bc -l 2>/dev/null || echo 0) )); then
        send_alert "WARNING" "Memory usage is ${memory}% (threshold: ${MEMORY_THRESHOLD}%)"
    fi
    if (( disk > DISK_THRESHOLD )); then
        send_alert "CRITICAL" "Disk usage is ${disk}% (threshold: ${DISK_THRESHOLD}%)"
    fi
    
    echo "$cpu|$memory|$disk|$load|$net_rx|$net_tx"
}

view_logs() {
    local log_file="${LOG_DIR}/app.log"
    if [ -f "$log_file" ]; then
        tail -f "$log_file"
    elif command -v journalctl &>/dev/null; then
        journalctl -f
    else
        echo -e "${YELLOW}No log file found. Tailing common logs...${NC}"
        tail -f /var/log/syslog /var/log/messages 2>/dev/null || echo "No accessible logs found."
    fi
}

show_dashboard() {
    clear
    local metrics
    metrics=$(collect_metrics)
    IFS='|' read -r cpu memory disk load net_rx net_tx <<< "$metrics"
    
    echo -e "${CYAN}╔══════════════════════════════════════════════════════════════════════╗${NC}"
    echo -e "${CYAN}║${NC}${WHITE}                        DEVOPS MONITORING DASHBOARD                   ${NC}${CYAN}║${NC}"
    echo -e "${CYAN}╚══════════════════════════════════════════════════════════════════════╝${NC}"
    echo ""
    echo -e "${BLUE}┌──────────────────────────────────────────────────────────────────────┐${NC}"
    echo -e "${BLUE}│${NC}${WHITE}                           SYSTEM RESOURCES                           ${NC}${BLUE}│${NC}"
    echo -e "${BLUE}├──────────────────────────────────────────────────────────────────────┤${NC}"
    printf "${BLUE}│${NC} CPU Usage:    "
    if (( $(echo "$cpu > $CPU_THRESHOLD" | bc -l 2>/dev/null || echo 0) )); then
        printf "${RED}%5.1f%%${NC}" "$cpu"
    else
        printf "${GREEN}%5.1f%%${NC}" "$cpu"
    fi
    echo -e "                                   ${BLUE}│${NC}"
    printf "${BLUE}│${NC} Memory Usage: "
    if (( $(echo "$memory > $MEMORY_THRESHOLD" | bc -l 2>/dev/null || echo 0) )); then
        printf "${RED}%5.1f%%${NC}" "$memory"
    else
        printf "${GREEN}%5.1f%%${NC}" "$memory"
    fi
    echo -e "                                   ${BLUE}│${NC}"
    printf "${BLUE}│${NC} Disk Usage:   "
    if (( disk > DISK_THRESHOLD )); then
        printf "${RED}%5s%%${NC}" "$disk"
    else
        printf "${GREEN}%5s%%${NC}" "$disk"
    fi
    echo -e "                                   ${BLUE}│${NC}"
    echo -e "${BLUE}│${NC} Load Average: $load           ${BLUE}│${NC}"
    echo -e "${BLUE}│${NC} Network RX/TX: ${net_rx} / ${net_tx} MB                   ${BLUE}│${NC}"
    echo -e "${BLUE}└──────────────────────────────────────────────────────────────────────┘${NC}"
    echo ""
    
    if [ ${#SERVICES[@]} -gt 0 ]; then
        echo -e "${MAGENTA}┌──────────────────────────────────────────────────────────────────────┐${NC}"
        echo -e "${MAGENTA}│${NC}${WHITE}                           SERVICE STATUS                            ${NC}${MAGENTA}│${NC}"
        echo -e "${MAGENTA}├──────────────────────────────────────────────────────────────────────┤${NC}"
        for svc in "${SERVICES[@]}"; do
            status=$(check_service_status "$svc")
            printf "${MAGENTA}│${NC} %-40s " "$svc"
            if [ "$status" = "active" ] || [ "$status" = "running" ]; then
                echo -e "${GREEN}[RUNNING]${NC}                            ${MAGENTA}│${NC}"
            else
                echo -e "${RED}[${status^^}]${NC}                            ${MAGENTA}│${NC}"
                send_alert "CRITICAL" "Service $svc is $status"
            fi
        done
        echo -e "${MAGENTA}└──────────────────────────────────────────────────────────────────────┘${NC}"
        echo ""
    fi
    
    echo -e "${YELLOW}┌──────────────────────────────────────────────────────────────────────┐${NC}"
    echo -e "${YELLOW}│${NC}${WHITE}                           MENU OPTIONS                              ${NC}${YELLOW}│${NC}"
    echo -e "${YELLOW}├──────────────────────────────────────────────────────────────────────┤${NC}"
    echo -e "${YELLOW}│${NC} [r] Refresh Dashboard  [l] View Logs  [s] Service Status  [q] Quit  ${YELLOW}│${NC}"
    echo -e "${YELLOW}│${NC} [c] Configure Alerts   [h] Health Check  [m] View Metrics          ${YELLOW}│${NC}"
    echo -e "${YELLOW}└──────────────────────────────────────────────────────────────────────┘${NC}"
    echo ""
    echo -e "${CYAN}Last updated: $(date '+%Y-%m-%d %H:%M:%S')${NC}"
}

run_health_check() {
    echo -e "${CYAN}Running health checks...${NC}"
    echo ""
    
    echo -e "${BLUE}System Health:${NC}"
    echo "  CPU: $(get_cpu_usage)%"
    echo "  Memory: $(get_memory_usage)%"
    echo "  Disk: $(get_disk_usage)%"
    echo "  Load: $(get_load_average)"
    echo ""
    
    echo -e "${BLUE}Service Health:${NC}"
    for svc in "${SERVICES[@]}"; do
        status=$(check_service_status "$svc")
        echo "  $svc: $status"
    done
    echo ""
    
    echo -e "${BLUE}Port Checks:${NC}"
    for port in 80 443 8000 8080 3000 5432 6379; do
        if ss -tln 2>/dev/null | grep -q ":$port " || netstat -tln 2>/dev/null | grep -q ":$port "; then
            echo "  Port $port: ${GREEN}OPEN${NC}"
        else
            echo "  Port $port: ${YELLOW}CLOSED${NC}"
        fi
    done
}

view_metrics() {
    local metrics_file="${METRICS_DIR}/metrics_$(date '+%Y%m%d').csv"
    if [ -f "$metrics_file" ]; then
        echo -e "${CYAN}Today's Metrics (last 20 entries):${NC}"
        echo ""
        tail -20 "$metrics_file" | column -t -s','
    else
        echo -e "${YELLOW}No metrics collected yet.${NC}"
    fi
}

configure_alerts() {
    echo -e "${CYAN}Alert Configuration${NC}"
    echo ""
    read -rp "CPU threshold [%] (current: $CPU_THRESHOLD): " input
    [ -n "$input" ] && CPU_THRESHOLD="$input"
    read -rp "Memory threshold [%] (current: $MEMORY_THRESHOLD): " input
    [ -n "$input" ] && MEMORY_THRESHOLD="$input"
    read -rp "Disk threshold [%] (current: $DISK_THRESHOLD): " input
    [ -n "$input" ] && DISK_THRESHOLD="$input"
    read -rp "Alert webhook URL (current: $ALERT_WEBHOOK): " input
    [ -n "$input" ] && ALERT_WEBHOOK="$input"
    echo -e "${GREEN}Alert configuration updated.${NC}"
}

load_config() {
    if [ -f "$CONFIG_FILE" ]; then
        log_info "Loading configuration from $CONFIG_FILE"
        if command -v yq &>/dev/null; then
            local interval
            interval=$(yq -r '.monitoring.interval // 2' "$CONFIG_FILE" 2>/dev/null)
            [ -n "$interval" ] && REFRESH_INTERVAL="$interval"
            
            local cpu_thresh
            cpu_thresh=$(yq -r '.monitoring.thresholds.cpu // 80' "$CONFIG_FILE" 2>/dev/null)
            [ -n "$cpu_thresh" ] && CPU_THRESHOLD="$cpu_thresh"
            
            local mem_thresh
            mem_thresh=$(yq -r '.monitoring.thresholds.memory // 85' "$CONFIG_FILE" 2>/dev/null)
            [ -n "$mem_thresh" ] && MEMORY_THRESHOLD="$mem_thresh"
            
            local disk_thresh
            disk_thresh=$(yq -r '.monitoring.thresholds.disk // 90' "$CONFIG_FILE" 2>/dev/null)
            [ -n "$disk_thresh" ] && DISK_THRESHOLD="$disk_thresh"
            
            local webhook
            webhook=$(yq -r '.monitoring.alert_webhook // ""' "$CONFIG_FILE" 2>/dev/null)
            [ -n "$webhook" ] && ALERT_WEBHOOK="$webhook"
        fi
    fi
}

show_help() {
    echo -e "${CYAN}DevOps System Monitor - Shell Version${NC}"
    echo ""
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -d, --dashboard    Start interactive dashboard (default)"
    echo "  -m, --metrics      Collect metrics once and exit"
    echo "  -l, --logs         View live logs"
    echo "  -h, --health       Run health check"
    echo "  -s, --services     Check service status"
    echo "  -i, --interval N   Set refresh interval in seconds (default: 2)"
    echo "  --help             Show this help message"
    echo ""
}

main() {
    local mode="dashboard"
    
    while [[ $# -gt 0 ]]; do
        case "$1" in
            -d|--dashboard)
                mode="dashboard"
                shift
                ;;
            -m|--metrics)
                mode="metrics"
                shift
                ;;
            -l|--logs)
                mode="logs"
                shift
                ;;
            -h|--health|--help)
                if [ "$1" = "--help" ]; then
                    show_help
                    exit 0
                fi
                mode="health"
                shift
                ;;
            -s|--services)
                mode="services"
                shift
                ;;
            -i|--interval)
                REFRESH_INTERVAL="$2"
                shift 2
                ;;
            *)
                echo "Unknown option: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    load_config
    
    case "$mode" in
        dashboard)
            log_info "Starting monitoring dashboard (refresh interval: ${REFRESH_INTERVAL}s)"
            while true; do
                show_dashboard
                read -rt "$REFRESH_INTERVAL" -n 1 key || true
                case "$key" in
                    q|Q)
                        echo -e "${GREEN}Goodbye!${NC}"
                        exit 0
                        ;;
                    l|L)
                        echo -e "${CYAN}Viewing logs (Ctrl+C to return)...${NC}"
                        trap 'show_dashboard' SIGINT
                        view_logs
                        trap - SIGINT
                        ;;
                    s|S)
                        run_health_check
                        read -rp "Press Enter to continue..."
                        ;;
                    c|C)
                        configure_alerts
                        read -rp "Press Enter to continue..."
                        ;;
                    h|H)
                        run_health_check
                        read -rp "Press Enter to continue..."
                        ;;
                    m|M)
                        view_metrics
                        read -rp "Press Enter to continue..."
                        ;;
                    r|R)
                        continue
                        ;;
                esac
            done
            ;;
        metrics)
            collect_metrics | while IFS='|' read -r cpu memory disk load net_rx net_tx; do
                echo "=== System Metrics ==="
                echo "CPU: ${cpu}%"
                echo "Memory: ${memory}%"
                echo "Disk: ${disk}%"
                echo "Load Average: $load"
                echo "Network RX/TX: $net_rx / $net_tx MB"
            done
            ;;
        logs)
            view_logs
            ;;
        health)
            run_health_check
            ;;
        services)
            echo -e "${CYAN}Service Status:${NC}"
            for svc in "${SERVICES[@]}"; do
                status=$(check_service_status "$svc")
                echo "  $svc: $status"
            done
            if [ ${#SERVICES[@]} -eq 0 ]; then
                echo "  No services configured."
            fi
            ;;
    esac
}

main "$@"
