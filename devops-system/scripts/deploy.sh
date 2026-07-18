#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEVOPS_ROOT="$(dirname "$SCRIPT_DIR")"
PROJECT_ROOT="$(dirname "$DEVOPS_ROOT")"
CONFIG_FILE="$DEVOPS_ROOT/config/config.yaml"
LOG_FILE="$DEVOPS_ROOT/logs/deploy-$(date +%Y%m%d-%H%M%S).log"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log() {
    echo -e "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "$LOG_FILE"
}

log_info() { log "${BLUE}[INFO]${NC} $1"; }
log_success() { log "${GREEN}[SUCCESS]${NC} $1"; }
log_warn() { log "${YELLOW}[WARN]${NC} $1"; }
log_error() { log "${RED}[ERROR]${NC} $1"; }

show_help() {
    echo "DevOps一键部署脚本"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  all              完整部署（环境检查+依赖安装+构建+启动）"
    echo "  infra            仅部署基础设施（MySQL/Redis/MinIO等）"
    echo "  build            构建所有服务"
    echo "  start            启动所有服务"
    echo "  stop             停止所有服务"
    echo "  restart          重启所有服务"
    echo "  update           更新代码并重新部署"
    echo "  rollback         回滚到上一个版本"
    echo "  status           查看服务状态"
    echo "  logs             查看服务日志"
    echo "  web              启动运维Web系统"
    echo "  init             初始化DevOps系统环境"
    echo ""
    echo "选项:"
    echo "  --env=<环境>     指定部署环境 (dev/prod)"
    echo "  --project=<ID>   指定项目ID"
    echo "  --service=<名称> 指定服务名称"
    echo "  --tag=<标签>     指定版本标签"
    echo "  -h, --help       显示帮助信息"
    echo ""
}

check_prerequisites() {
    log_info "检查前置依赖..."
    
    local missing=0
    
    if ! command -v docker &> /dev/null; then
        log_error "Docker 未安装"
        missing=1
    else
        log_success "Docker: $(docker --version)"
    fi
    
    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        log_error "Docker Compose 未安装"
        missing=1
    else
        if docker compose version &> /dev/null; then
            log_success "Docker Compose: $(docker compose version --short)"
        else
            log_success "Docker Compose: $(docker-compose --version)"
        fi
    fi
    
    if ! command -v python3 &> /dev/null; then
        log_error "Python3 未安装"
        missing=1
    else
        log_success "Python3: $(python3 --version)"
    fi
    
    if ! command -v go &> /dev/null; then
        log_warn "Go 未安装（如需从源码构建Go后端需要）"
    else
        log_success "Go: $(go version)"
    fi
    
    if ! command -v node &> /dev/null; then
        log_warn "Node.js 未安装（如需构建前端需要）"
    else
        log_success "Node.js: $(node --version)"
    fi
    
    if [ $missing -eq 1 ]; then
        log_error "前置依赖检查失败，请安装缺失的依赖后重试"
        exit 1
    fi
    
    log_success "前置依赖检查完成"
}

init_devops() {
    log_info "初始化DevOps系统..."
    
    mkdir -p "$DEVOPS_ROOT/logs"
    mkdir -p "$DEVOPS_ROOT/data"
    mkdir -p "$DEVOPS_ROOT/data/backups"
    
    if [ ! -f "$DEVOPS_ROOT/web/backend/requirements.txt" ]; then
        log_warn "Web后端依赖文件不存在，跳过Python依赖安装"
    else
        log_info "安装Python依赖..."
        cd "$DEVOPS_ROOT/web/backend"
        python3 -m pip install -r requirements.txt
    fi
    
    log_success "DevOps系统初始化完成"
}

backup_current() {
    log_info "备份当前版本..."
    local backup_dir="$DEVOPS_ROOT/data/backups/backup-$(date +%Y%m%d-%H%M%S)"
    mkdir -p "$backup_dir"
    
    if [ -d "$PROJECT_ROOT/backend-go/bin" ]; then
        cp -r "$PROJECT_ROOT/backend-go/bin" "$backup_dir/" 2>/dev/null || true
    fi
    
    if [ -d "$PROJECT_ROOT/frontend-vue/dist" ]; then
        cp -r "$PROJECT_ROOT/frontend-vue/dist" "$backup_dir/" 2>/dev/null || true
    fi
    
    echo "$backup_dir" > "$DEVOPS_ROOT/data/last_backup.txt"
    log_success "备份完成: $backup_dir"
}

deploy_infra() {
    log_info "部署基础设施..."
    cd "$PROJECT_ROOT"
    
    if [ -f "$PROJECT_ROOT/deploy/docker-compose.dev.yml" ]; then
        docker compose -f deploy/docker-compose.dev.yml up -d
        log_success "基础设施启动完成"
        
        log_info "等待服务健康检查..."
        sleep 10
        
        log_success "基础设施部署完成"
    else
        log_error "Docker Compose文件不存在"
        return 1
    fi
}

build_services() {
    log_info "构建服务..."
    
    cd "$PROJECT_ROOT"
    
    if [ -d "$PROJECT_ROOT/frontend-vue" ] && [ -f "$PROJECT_ROOT/frontend-vue/package.json" ]; then
        log_info "构建Vue前端..."
        cd "$PROJECT_ROOT/frontend-vue"
        if [ ! -d "node_modules" ]; then
            npm install
        fi
        npm run build
        log_success "Vue前端构建完成"
    fi
    
    if [ -d "$PROJECT_ROOT/backend-go" ] && [ -f "$PROJECT_ROOT/backend-go/go.mod" ]; then
        log_info "构建Go后端..."
        cd "$PROJECT_ROOT/backend-go"
        mkdir -p bin
        go build -o bin/server ./cmd/server
        log_success "Go后端构建完成"
    fi
    
    if [ -d "$PROJECT_ROOT/backend-python" ] && [ -f "$PROJECT_ROOT/backend-python/Dockerfile" ]; then
        log_info "构建Python OCR服务镜像..."
        cd "$PROJECT_ROOT"
        docker compose -f deploy/docker-compose.dev.yml build python-ocr
        log_success "Python OCR服务构建完成"
    fi
    
    cd "$PROJECT_ROOT"
    log_success "所有服务构建完成"
}

start_services() {
    log_info "启动所有服务..."
    cd "$PROJECT_ROOT"
    
    deploy_infra
    
    if [ -x "$PROJECT_ROOT/backend-go/bin/server" ]; then
        log_info "启动Go后端服务..."
        cd "$PROJECT_ROOT/backend-go"
        nohup ./bin/server > "$DEVOPS_ROOT/logs/backend-go.log" 2>&1 &
        echo $! > "$DEVOPS_ROOT/data/backend-go.pid"
        log_success "Go后端已启动 (PID: $(cat $DEVOPS_ROOT/data/backend-go.pid))"
    fi
    
    log_success "所有服务启动完成"
    show_status
}

stop_services() {
    log_info "停止所有服务..."
    
    if [ -f "$DEVOPS_ROOT/data/backend-go.pid" ]; then
        local pid=$(cat "$DEVOPS_ROOT/data/backend-go.pid")
        if kill -0 $pid 2>/dev/null; then
            kill $pid
            log_success "Go后端已停止 (PID: $pid)"
        fi
        rm -f "$DEVOPS_ROOT/data/backend-go.pid"
    fi
    
    cd "$PROJECT_ROOT"
    if [ -f "$PROJECT_ROOT/deploy/docker-compose.dev.yml" ]; then
        docker compose -f deploy/docker-compose.dev.yml down
        log_success "Docker服务已停止"
    fi
    
    log_success "所有服务已停止"
}

restart_services() {
    stop_services
    sleep 3
    start_services
}

update_services() {
    log_info "更新代码并重新部署..."
    
    backup_current
    
    cd "$PROJECT_ROOT"
    if [ -d ".git" ]; then
        log_info "拉取最新代码..."
        git pull
    fi
    
    build_services
    restart_services
    
    log_success "更新部署完成"
}

rollback() {
    log_info "回滚到上一个版本..."
    
    if [ ! -f "$DEVOPS_ROOT/data/last_backup.txt" ]; then
        log_error "没有找到备份记录"
        return 1
    fi
    
    local backup_dir=$(cat "$DEVOPS_ROOT/data/last_backup.txt")
    if [ ! -d "$backup_dir" ]; then
        log_error "备份目录不存在: $backup_dir"
        return 1
    fi
    
    stop_services
    
    if [ -d "$backup_dir/bin" ] && [ -d "$PROJECT_ROOT/backend-go" ]; then
        cp -r "$backup_dir/bin" "$PROJECT_ROOT/backend-go/"
        log_success "已恢复Go后端二进制文件"
    fi
    
    if [ -d "$backup_dir/dist" ] && [ -d "$PROJECT_ROOT/frontend-vue" ]; then
        rm -rf "$PROJECT_ROOT/frontend-vue/dist"
        cp -r "$backup_dir/dist" "$PROJECT_ROOT/frontend-vue/"
        log_success "已恢复Vue前端构建文件"
    fi
    
    start_services
    log_success "回滚完成"
}

show_status() {
    echo ""
    echo "=========================================="
    echo "          服务状态监控"
    echo "=========================================="
    echo ""
    
    echo "Docker容器状态:"
    cd "$PROJECT_ROOT"
    docker compose -f deploy/docker-compose.dev.yml ps 2>/dev/null || echo "  (无运行中的Docker容器)"
    echo ""
    
    echo "应用服务状态:"
    
    if [ -f "$DEVOPS_ROOT/data/backend-go.pid" ]; then
        local pid=$(cat "$DEVOPS_ROOT/data/backend-go.pid")
        if kill -0 $pid 2>/dev/null; then
            echo "  Go后端: 运行中 (PID: $pid, 端口: 8088)"
        else
            echo "  Go后端: 已停止"
        fi
    else
        echo "  Go后端: 未启动"
    fi
    
    echo ""
    echo "端口监听状态:"
    for port in 3306 6379 8083 8088 5173 9000 9001; do
        if command -v netstat &> /dev/null; then
            netstat -tlnp 2>/dev/null | grep -q ":$port " && echo "  端口 $port: 监听中" || echo "  端口 $port: 未监听"
        elif command -v ss &> /dev/null; then
            ss -tlnp 2>/dev/null | grep -q ":$port " && echo "  端口 $port: 监听中" || echo "  端口 $port: 未监听"
        fi
    done
    
    echo ""
    echo "=========================================="
}

show_logs() {
    local service=${1:-""}
    
    cd "$PROJECT_ROOT"
    
    case $service in
        "mysql"|"redis"|"minio"|"python-ocr"|"zookeeper"|"kafka")
            docker compose -f deploy/docker-compose.dev.yml logs -f --tail=100 $service
            ;;
        "backend-go"|"go")
            if [ -f "$DEVOPS_ROOT/logs/backend-go.log" ]; then
                tail -f "$DEVOPS_ROOT/logs/backend-go.log"
            else
                log_error "Go后端日志文件不存在"
            fi
            ;;
        *)
            echo "可用服务: mysql, redis, minio, python-ocr, kafka, backend-go"
            docker compose -f deploy/docker-compose.dev.yml logs --tail=50
            ;;
    esac
}

start_web() {
    log_info "启动DevOps Web运维系统..."
    cd "$DEVOPS_ROOT/web/backend"
    
    if command -v uvicorn &> /dev/null; then
        uvicorn app.main:app --host 0.0.0.0 --port 9000 --reload
    else
        python3 -m uvicorn app.main:app --host 0.0.0.0 --port 9000 --reload
    fi
}

mkdir -p "$DEVOPS_ROOT/logs"
cd "$PROJECT_ROOT"

COMMAND="all"
PROJECT_ID=""
SERVICE_NAME=""
ENV="dev"
TAG=""

while [[ $# -gt 0 ]]; do
    case $1 in
        all|infra|build|start|stop|restart|update|rollback|status|logs|web|init)
            COMMAND="$1"
            shift
            ;;
        --env=*)
            ENV="${1#*=}"
            shift
            ;;
        --project=*)
            PROJECT_ID="${1#*=}"
            shift
            ;;
        --service=*)
            SERVICE_NAME="${1#*=}"
            shift
            ;;
        --tag=*)
            TAG="${1#*=}"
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

log_info "=========================================="
log_info "  DevOps运维系统 - 部署脚本"
log_info "  命令: $COMMAND"
log_info "  项目根目录: $PROJECT_ROOT"
log_info "=========================================="
echo ""

case $COMMAND in
    "all")
        check_prerequisites
        init_devops
        backup_current
        build_services
        start_services
        ;;
    "init")
        check_prerequisites
        init_devops
        ;;
    "infra")
        deploy_infra
        ;;
    "build")
        build_services
        ;;
    "start")
        start_services
        ;;
    "stop")
        stop_services
        ;;
    "restart")
        restart_services
        ;;
    "update")
        update_services
        ;;
    "rollback")
        rollback
        ;;
    "status")
        show_status
        ;;
    "logs")
        show_logs $SERVICE_NAME
        ;;
    "web")
        start_web
        ;;
    *)
        log_error "未知命令: $COMMAND"
        show_help
        exit 1
        ;;
esac
