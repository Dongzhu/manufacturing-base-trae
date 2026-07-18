#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WEB_DIR="$SCRIPT_DIR/web/backend"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}==========================================${NC}"
echo -e "${BLUE}  DevOps智能运维平台启动器${NC}"
echo -e "${BLUE}==========================================${NC}"
echo ""

cd "$SCRIPT_DIR"

echo -e "${BLUE}[1/4]${NC} 检查Python环境..."
if ! command -v python3 &> /dev/null; then
    echo -e "${RED}[错误]${NC} 未找到Python3，请先安装Python 3.8+"
    exit 1
fi
PYTHON_CMD=python3
echo -e "${GREEN}[OK]${NC} Python环境: $($PYTHON_CMD --version)"
echo ""

echo -e "${BLUE}[2/4]${NC} 检查/安装依赖..."
if [ ! -d "$WEB_DIR/venv" ]; then
    echo "创建虚拟环境..."
    $PYTHON_CMD -m venv "$WEB_DIR/venv"
fi
source "$WEB_DIR/venv/bin/activate"
pip install -r "$WEB_DIR/requirements.txt" -q
echo -e "${GREEN}[OK]${NC} 依赖已就绪"
echo ""

echo -e "${BLUE}[3/4]${NC} 创建必要目录..."
mkdir -p "$SCRIPT_DIR/logs"
mkdir -p "$SCRIPT_DIR/data"
mkdir -p "$SCRIPT_DIR/data/backups"
echo -e "${GREEN}[OK]${NC} 目录已创建"
echo ""

echo -e "${BLUE}[4/4]${NC} 启动DevOps Web服务..."
echo ""
echo -e "${GREEN}==========================================${NC}"
echo -e "${GREEN}  服务启动中...${NC}"
echo -e "${GREEN}  访问地址: http://localhost:9000${NC}"
echo -e "${GREEN}  账号: 请通过 DEVOPS_ADMIN_USERNAME / DEVOPS_ADMIN_PASSWORD 配置${NC}"
echo -e "${GREEN}  按 Ctrl+C 停止服务${NC}"
echo -e "${GREEN}==========================================${NC}"
echo ""

cd "$WEB_DIR"
exec uvicorn app.main:app --host 0.0.0.0 --port 9000 --reload
