@echo off
chcp 65001 >nul
echo ========================================
echo   DevOps智能运维平台启动脚本
echo ========================================
echo.

cd /d "%~dp0web\backend"

echo [1/2] 检查Python依赖...
pip install -r requirements.txt -q

echo.
echo [2/2] 启动Web服务...
echo.
echo ========================================
echo   服务启动成功！
echo   API文档: http://localhost:9000/api/docs
echo   运维面板: http://localhost:9000/dashboard
echo   账号: 请通过 DEVOPS_ADMIN_USERNAME / DEVOPS_ADMIN_PASSWORD 配置
echo ========================================
echo.
echo 按 Ctrl+C 停止服务
echo.

python -m uvicorn app.main:app --host 0.0.0.0 --port 9000
