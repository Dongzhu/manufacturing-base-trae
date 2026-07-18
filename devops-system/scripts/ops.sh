#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEVOPS_ROOT="$(dirname "$SCRIPT_DIR")"
PROJECT_ROOT="$(dirname "$DEVOPS_ROOT")"
LOG_DIR="$DEVOPS_ROOT/logs"
DATA_DIR="$DEVOPS_ROOT/data"
BACKUP_DIR="$DATA_DIR/backups"
LOG_FILE="$LOG_DIR/ops-$(date +%Y%m%d-%H%M%S).log"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
MAGENTA='\033[0;35m'
NC='\033[0m'

mkdir -p "$LOG_DIR" "$DATA_DIR" "$BACKUP_DIR"

log() {
    echo -e "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "$LOG_FILE"
}

log_info() { log "${BLUE}[INFO]${NC} $1"; }
log_success() { log "${GREEN}[SUCCESS]${NC} $1"; }
log_warn() { log "${YELLOW}[WARN]${NC} $1"; }
log_error() { log "${RED}[ERROR]${NC} $1"; }
log_cmd() { log "${MAGENTA}[CMD]${NC} $1"; }

show_help() {
    echo "DevOps一键运维脚本"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "运维命令:"
    echo "  backup-db        备份数据库"
    echo "  restore-db       恢复数据库"
    echo "  backup-all       全量备份（数据库+配置+构建产物）"
    echo "  clean-logs       清理日志文件"
    echo "  clean-cache      清理缓存和临时文件"
    echo "  clean-docker     清理Docker无用资源"
    echo "  scale            服务扩缩容"
    echo "  config-get       查看配置"
    echo "  config-set       修改配置"
    echo "  db-migrate       执行数据库迁移"
    echo "  db-seed          填充测试数据"
    echo "  db-console       进入数据库控制台"
    echo "  shell            进入容器Shell"
    echo "  health           健康检查"
    echo "  diagnose         系统诊断"
    echo "  performance      性能分析"
    echo "  security-check   安全检查"
    echo "  ssl-setup        SSL证书配置"
    echo "  user-manage      用户管理"
    echo ""
    echo "选项:"
    echo "  --service=<名称> 指定服务名称"
    echo "  --file=<路径>    指定文件路径"
    echo "  --replicas=<数量> 副本数量"
    echo "  --days=<天数>    保留天数"
    echo "  -h, --help       显示帮助信息"
    echo ""
}

backup_database() {
    log_info "开始数据库备份..."
    
    local timestamp=$(date +%Y%m%d-%H%M%S)
    local backup_file="$BACKUP_DIR/db-backup-$timestamp.sql"
    
    cd "$PROJECT_ROOT"
    
    if docker compose -f deploy/docker-compose.dev.yml ps mysql 2>/dev/null | grep -q "Up"; then
        log_cmd "执行mysqldump..."
        docker compose -f deploy/docker-compose.dev.yml exec -T mysql mysqldump -uroot -p123456 manufacturing > "$backup_file"
        
        gzip "$backup_file"
        backup_file="$backup_file.gz"
        
        local size=$(du -h "$backup_file" | cut -f1)
        log_success "数据库备份完成: $backup_file (大小: $size)"
        echo "$backup_file" > "$DATA_DIR/last_db_backup.txt"
    else
        log_error "MySQL服务未运行"
        return 1
    fi
}

restore_database() {
    local backup_file=${1:-""}
    
    if [ -z "$backup_file" ]; then
        if [ -f "$DATA_DIR/last_db_backup.txt" ]; then
            backup_file=$(cat "$DATA_DIR/last_db_backup.txt")
        else
            log_error "请指定备份文件路径"
            echo "用法: $0 restore-db --file=<备份文件路径>"
            return 1
        fi
    fi
    
    if [ ! -f "$backup_file" ]; then
        log_error "备份文件不存在: $backup_file"
        return 1
    fi
    
    log_warn "即将恢复数据库，这将覆盖当前数据！"
    read -p "确认继续？(yes/no): " confirm
    if [ "$confirm" != "yes" ]; then
        log_info "已取消"
        return 0
    fi
    
    cd "$PROJECT_ROOT"
    
    if [[ $backup_file == *.gz ]]; then
        log_cmd "解压并恢复数据库..."
        gunzip -c "$backup_file" | docker compose -f deploy/docker-compose.dev.yml exec -T mysql -uroot -p123456 manufacturing
    else
        log_cmd "恢复数据库..."
        cat "$backup_file" | docker compose -f deploy/docker-compose.dev.yml exec -T mysql -uroot -p123456 manufacturing
    fi
    
    log_success "数据库恢复完成"
}

backup_all() {
    log_info "开始全量备份..."
    local timestamp=$(date +%Y%m%d-%H%M%S)
    local backup_path="$BACKUP_DIR/full-backup-$timestamp"
    mkdir -p "$backup_path"
    
    backup_database
    if [ -f "$DATA_DIR/last_db_backup.txt" ]; then
        local db_backup=$(cat "$DATA_DIR/last_db_backup.txt")
        cp "$db_backup" "$backup_path/"
    fi
    
    if [ -d "$PROJECT_ROOT/.env" ]; then
        cp "$PROJECT_ROOT/.env" "$backup_path/" 2>/dev/null || true
    fi
    
    if [ -d "$PROJECT_ROOT/backend-go/bin" ]; then
        cp -r "$PROJECT_ROOT/backend-go/bin" "$backup_path/" 2>/dev/null || true
    fi
    
    if [ -d "$PROJECT_ROOT/frontend-vue/dist" ]; then
        cp -r "$PROJECT_ROOT/frontend-vue/dist" "$backup_path/" 2>/dev/null || true
    fi
    
    cd "$BACKUP_DIR"
    tar -czf "full-backup-$timestamp.tar.gz" "full-backup-$timestamp"
    rm -rf "$backup_path"
    
    local size=$(du -h "$BACKUP_DIR/full-backup-$timestamp.tar.gz" | cut -f1)
    log_success "全量备份完成: $BACKUP_DIR/full-backup-$timestamp.tar.gz (大小: $size)"
}

clean_logs() {
    local days=${1:-30}
    log_info "清理 ${days} 天前的日志文件..."
    
    find "$LOG_DIR" -name "*.log" -type f -mtime +$days -delete 2>/dev/null || true
    find "$LOG_DIR" -name "*.log.err" -type f -mtime +$days -delete 2>/dev/null || true
    find "$LOG_DIR" -name "*.gz" -type f -mtime +$days -delete 2>/dev/null || true
    
    log_cmd "Docker容器日志清理..."
    cd "$PROJECT_ROOT"
    docker compose -f deploy/docker-compose.dev.yml exec -T mysql truncate -s 0 /var/lib/mysql/*.log 2>/dev/null || true
    
    log_success "日志清理完成"
}

clean_cache() {
    log_info "清理缓存和临时文件..."
    
    if [ -d "$PROJECT_ROOT/frontend-vue/node_modules/.cache" ]; then
        rm -rf "$PROJECT_ROOT/frontend-vue/node_modules/.cache"
        log_success "已清理Vue构建缓存"
    fi
    
    if [ -d "$PROJECT_ROOT/backend-go/tmp" ]; then
        rm -rf "$PROJECT_ROOT/backend-go/tmp"
        log_success "已清理Go临时文件"
    fi
    
    find "$PROJECT_ROOT" -name "*.tmp" -type f -delete 2>/dev/null || true
    find "$PROJECT_ROOT" -name ".DS_Store" -type f -delete 2>/dev/null || true
    
    log_cmd "Redis缓存清理..."
    cd "$PROJECT_ROOT"
    if docker compose -f deploy/docker-compose.dev.yml ps redis 2>/dev/null | grep -q "Up"; then
        docker compose -f deploy/docker-compose.dev.yml exec -T redis redis-cli FLUSHALL
        log_success "已清理Redis缓存"
    fi
    
    log_success "缓存清理完成"
}

clean_docker() {
    log_info "清理Docker无用资源..."
    
    log_cmd "清理未使用的镜像..."
    docker image prune -af
    
    log_cmd "清理未使用的容器..."
    docker container prune -f
    
    log_cmd "清理未使用的网络..."
    docker network prune -f
    
    log_cmd "清理未使用的卷..."
    docker volume prune -f
    
    log_cmd "清理构建缓存..."
    docker builder prune -af
    
    log_success "Docker清理完成"
}

scale_service() {
    local service=$1
    local replicas=$2
    
    if [ -z "$service" ] || [ -z "$replicas" ]; then
        log_error "请指定服务名和副本数量"
        echo "用法: $0 scale --service=<服务名> --replicas=<数量>"
        return 1
    fi
    
    cd "$PROJECT_ROOT"
    log_cmd "扩缩容服务 $service 到 $replicas 个副本..."
    docker compose -f deploy/docker-compose.dev.yml up -d --scale $service=$replicas $service
    log_success "服务扩缩容完成"
}

db_migrate() {
    log_info "执行数据库迁移..."
    cd "$PROJECT_ROOT"
    
    if [ -f "$PROJECT_ROOT/backend-go/cmd/migrate/main.go" ]; then
        cd "$PROJECT_ROOT/backend-go"
        go run ./cmd/migrate
        log_success "数据库迁移完成"
    else
        log_error "迁移脚本不存在"
    fi
}

db_seed() {
    log_info "填充测试数据..."
    cd "$PROJECT_ROOT"
    
    if [ -f "$PROJECT_ROOT/backend-go/cmd/seed/main.go" ]; then
        cd "$PROJECT_ROOT/backend-go"
        go run ./cmd/seed
        log_success "测试数据填充完成"
    else
        log_error "Seed脚本不存在"
    fi
}

db_console() {
    cd "$PROJECT_ROOT"
    if docker compose -f deploy/docker-compose.dev.yml ps mysql 2>/dev/null | grep -q "Up"; then
        docker compose -f deploy/docker-compose.dev.yml exec mysql mysql -uroot -p123456 manufacturing
    else
        log_error "MySQL服务未运行"
    fi
}

service_shell() {
    local service=$1
    if [ -z "$service" ]; then
        echo "可用服务: mysql, redis, minio, python-ocr, kafka"
        return 1
    fi
    
    cd "$PROJECT_ROOT"
    docker compose -f deploy/docker-compose.dev.yml exec $service /bin/bash 2>/dev/null || \
    docker compose -f deploy/docker-compose.dev.yml exec $service /bin/sh 2>/dev/null || \
    docker compose -f deploy/docker-compose.dev.yml exec $service sh
}

health_check() {
    echo ""
    echo "=========================================="
    echo "          健康检查报告"
    echo "=========================================="
    echo ""
    
    local all_healthy=true
    
    echo "1. Docker服务健康状态:"
    cd "$PROJECT_ROOT"
    docker compose -f deploy/docker-compose.dev.yml ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}" 2>/dev/null
    echo ""
    
    echo "2. 端口连通性检查:"
    local services=("mysql:3306" "redis:6379" "minio:9000" "python-ocr:8083" "backend-go:8088")
    for svc in "${services[@]}"; do
        IFS=':' read -r name port <<< "$svc"
        if command -v nc &> /dev/null; then
            if nc -z localhost $port 2>/dev/null; then
                echo "  ✓ $name (端口 $port): 正常"
            else
                echo "  ✗ $name (端口 $port): 异常"
                all_healthy=false
            fi
        else
            if timeout 2 bash -c "echo >/dev/tcp/localhost/$port" 2>/dev/null; then
                echo "  ✓ $name (端口 $port): 正常"
            else
                echo "  ✗ $name (端口 $port): 异常"
                all_healthy=false
            fi
        fi
    done
    echo ""
    
    echo "3. HTTP健康检查:"
    if curl -s http://localhost:8083/health 2>/dev/null | grep -q "ok\|healthy\|status"; then
        echo "  ✓ Python OCR服务: 健康"
    else
        echo "  - Python OCR服务: 未响应或未提供健康接口"
    fi
    
    if curl -s http://localhost:8088/api/v1/health 2>/dev/null; then
        echo "  ✓ Go后端服务: 健康"
    else
        echo "  - Go后端服务: 未响应"
    fi
    echo ""
    
    echo "4. 系统资源:"
    echo "  CPU使用率: $(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | cut -d'%' -f1)%"
    echo "  内存使用率: $(free | grep Mem | awk '{printf "%.1f", $3/$2 * 100}')%"
    echo "  磁盘使用率: $(df -h / | tail -1 | awk '{print $5}')"
    echo ""
    
    echo "=========================================="
    if $all_healthy; then
        echo "  整体状态: 健康"
    else
        echo "  整体状态: 存在异常"
    fi
    echo "=========================================="
}

system_diagnose() {
    log_info "开始系统诊断..."
    echo ""
    
    echo "=========================================="
    echo "        系统诊断报告"
    echo "=========================================="
    echo ""
    
    echo "1. 系统信息:"
    echo "  操作系统: $(uname -s) $(uname -r)"
    echo "  主机名: $(hostname)"
    echo "  运行时间: $(uptime -p 2>/dev/null || uptime)"
    echo ""
    
    echo "2. 资源使用详情:"
    echo "  CPU核心数: $(nproc)"
    echo "  内存总量: $(free -h | grep Mem | awk '{print $2}')"
    echo "  内存已用: $(free -h | grep Mem | awk '{print $3}')"
    echo "  内存可用: $(free -h | grep Mem | awk '{print $7}')"
    echo "  磁盘总量: $(df -h / | tail -1 | awk '{print $2}')"
    echo "  磁盘已用: $(df -h / | tail -1 | awk '{print $3}')"
    echo ""
    
    echo "3. Docker信息:"
    echo "  Docker版本: $(docker --version 2>/dev/null || echo '未安装')"
    echo "  运行中容器: $(docker ps -q 2>/dev/null | wc -l)"
    echo "  容器总数: $(docker ps -aq 2>/dev/null | wc -l)"
    echo "  镜像数量: $(docker images -q 2>/dev/null | wc -l)"
    echo ""
    
    echo "4. 网络检查:"
    echo "  Docker网络:"
    docker network ls --format "    {{.Name}}" 2>/dev/null
    echo ""
    
    echo "5. 最近错误日志:"
    echo "  Docker容器最近错误:"
    cd "$PROJECT_ROOT"
    docker compose -f deploy/docker-compose.dev.yml logs --tail=20 2>/dev/null | grep -i "error\|fail\|exception" | tail -10 || echo "  (无错误)"
    echo ""
    
    echo "=========================================="
    log_success "诊断完成"
}

performance_analysis() {
    log_info "性能分析..."
    echo ""
    
    echo "=========================================="
    echo "        性能分析报告"
    echo "=========================================="
    echo ""
    
    echo "1. CPU使用TOP 10进程:"
    ps aux --sort=-%cpu | head -11
    echo ""
    
    echo "2. 内存使用TOP 10进程:"
    ps aux --sort=-%mem | head -11
    echo ""
    
    echo "3. Docker容器资源使用:"
    docker stats --no-stream 2>/dev/null || echo "  (无运行中的容器或无法获取统计)"
    echo ""
    
    echo "4. IO统计:"
    if command -v iostat &> /dev/null; then
        iostat -x 1 1
    else
        echo "  (iostat不可用)"
    fi
    echo ""
    
    echo "=========================================="
}

security_check() {
    log_info "安全检查..."
    echo ""
    
    echo "=========================================="
    echo "        安全检查报告"
    echo "=========================================="
    echo ""
    
    local issues=0
    
    echo "1. 配置文件权限检查:"
    if [ -f "$PROJECT_ROOT/.env" ]; then
        local perms=$(stat -c "%a" "$PROJECT_ROOT/.env" 2>/dev/null)
        if [ "$perms" = "600" ] || [ "$perms" = "644" ]; then
            echo "  ✓ .env文件权限正常 ($perms)"
        else
            echo "  ⚠ .env文件权限为 $perms, 建议设置为 600"
            issues=$((issues+1))
        fi
    fi
    echo ""
    
    echo "2. 默认密码检查:"
    if grep -q "123456\|password\|admin" "$PROJECT_ROOT/.env" 2>/dev/null; then
        echo "  ⚠ 检测到可能的默认密码，请修改生产环境密码"
        issues=$((issues+1))
    else
        echo "  ✓ 未检测到明显默认密码"
    fi
    echo ""
    
    echo "3. Docker安全:"
    if docker info 2>/dev/null | grep -q "rootless"; then
        echo "  ✓ Docker运行在rootless模式"
    else
        echo "  - Docker运行在root模式"
    fi
    echo ""
    
    echo "4. 端口暴露检查:"
    echo "  监听端口:"
    netstat -tlnp 2>/dev/null | grep LISTEN | awk '{print "    " $4}' | sort -u || ss -tlnp | grep LISTEN | awk '{print "    " $4}'
    echo ""
    
    echo "=========================================="
    if [ $issues -eq 0 ]; then
        echo "  安全检查通过"
    else
        echo "  发现 $issues 个潜在安全问题"
    fi
    echo "=========================================="
}

COMMAND=""
SERVICE_NAME=""
FILE_PATH=""
REPLICAS=""
DAYS="30"

while [[ $# -gt 0 ]]; do
    case $1 in
        backup-db|restore-db|backup-all|clean-logs|clean-cache|clean-docker|scale|config-get|config-set|db-migrate|db-seed|db-console|shell|health|diagnose|performance|security-check|ssl-setup|user-manage)
            COMMAND="$1"
            shift
            ;;
        --service=*)
            SERVICE_NAME="${1#*=}"
            shift
            ;;
        --file=*)
            FILE_PATH="${1#*=}"
            shift
            ;;
        --replicas=*)
            REPLICAS="${1#*=}"
            shift
            ;;
        --days=*)
            DAYS="${1#*=}"
            shift
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            log_error "未知参数: $1"
            show_help
            exit 1
            ;;
    esac
done

if [ -z "$COMMAND" ]; then
    show_help
    exit 0
fi

log_info "=========================================="
log_info "  DevOps运维系统 - 运维脚本"
log_info "  命令: $COMMAND"
log_info "=========================================="
echo ""

case $COMMAND in
    "backup-db") backup_database ;;
    "restore-db") restore_database "$FILE_PATH" ;;
    "backup-all") backup_all ;;
    "clean-logs") clean_logs "$DAYS" ;;
    "clean-cache") clean_cache ;;
    "clean-docker") clean_docker ;;
    "scale") scale_service "$SERVICE_NAME" "$REPLICAS" ;;
    "db-migrate") db_migrate ;;
    "db-seed") db_seed ;;
    "db-console") db_console ;;
    "shell") service_shell "$SERVICE_NAME" ;;
    "health") health_check ;;
    "diagnose") system_diagnose ;;
    "performance") performance_analysis ;;
    "security-check") security_check ;;
    *)
        log_error "未知命令: $COMMAND"
        show_help
        exit 1
        ;;
esac
