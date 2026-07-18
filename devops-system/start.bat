@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo ==========================================
echo   DevOps智能运维平台启动器
echo ==========================================
echo.

cd /d "%~dp0"

set SCRIPT_DIR=%~dp0
set WEB_DIR=%SCRIPT_DIR%web\backend
set CONFIG_DIR=%SCRIPT_DIR%config

echo [1/4] 检查Python环境...
python --version >nul 2>&1
if errorlevel 1 (
    echo [错误] 未找到Python，请先安装Python 3.8+
    pause
    exit /b 1
)
echo [OK] Python环境正常
echo.

echo [2/4] 检查/安装依赖...
if not exist "%WEB_DIR%\venv" (
    echo 创建虚拟环境...
    python -m venv "%WEB_DIR%\venv"
)
call "%WEB_DIR%\venv\Scripts\activate.bat"
pip install -r "%WEB_DIR%\requirements.txt" -q
echo [OK] 依赖已就绪
echo.

echo [3/4] 创建必要目录...
if not exist "%SCRIPT_DIR%logs" mkdir "%SCRIPT_DIR%logs"
if not exist "%SCRIPT_DIR%data" mkdir "%SCRIPT_DIR%data"
if not exist "%SCRIPT_DIR%data\backups" mkdir "%SCRIPT_DIR%data\backups"
echo [OK] 目录已创建
echo.

echo [4/4] 启动DevOps Web服务...
echo.
echo ==========================================
echo   服务启动中...
echo   访问地址: http://localhost:9000
echo   账号: 请通过 DEVOPS_ADMIN_USERNAME / DEVOPS_ADMIN_PASSWORD 配置
echo   按 Ctrl+C 停止服务
echo ==========================================
echo.

cd /d "%WEB_DIR%"
python -m uvicorn app.main:app --host 0.0.0.0 --port 9000 --reload

pause
