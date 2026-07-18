from typing import Any, Dict, List, Optional
from fastapi import APIRouter, Depends, HTTPException, Query
from pydantic import BaseModel, Field
from app.api.deps import get_current_user, get_services, get_current_active_superuser

router = APIRouter(prefix="/api", tags=["部署"])


# 安全：branch 正则白名单，防止 git argument injection（如 --upload-pack=cmd）。
# 仅允许 Git 分支/标签的合法字符：字母、数字、点、斜杠、下划线、连字符，1-100 字符。
_BRANCH_PATTERN = r"^[A-Za-z0-9._/-]{1,100}$"


class DeployRequest(BaseModel):
    type: str = "full"
    branch: str = Field(default="main", pattern=_BRANCH_PATTERN, description="Git 分支名（仅允许字母/数字/._/-）")
    services: Optional[List[str]] = None


class ScaleRequest(BaseModel):
    replicas: int


@router.post("/deploy", summary="触发部署")
async def trigger_deploy(
    request: DeployRequest,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    if services.deploy.is_deploying():
        return {
            "success": False,
            "error": "已有部署任务在进行中",
            "current": services.deploy.get_current_deploy()
        }
    
    result = services.deploy.deploy(
        deploy_type=request.type,
        branch=request.branch,
        services=request.services
    )
    
    services.logs.add_log("INFO", f"部署任务已触发: {result.get('deploy_id')}", "deploy")
    return result


@router.get("/deploy/history", summary="部署历史")
async def get_deploy_history(
    limit: int = Query(default=20, ge=1, le=100),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    history = services.deploy.get_deploy_history(limit=limit)
    current = services.deploy.get_current_deploy()
    return {
        "history": history,
        "current": current,
        "is_deploying": services.deploy.is_deploying()
    }


@router.get("/deploy/{deploy_id}", summary="获取部署状态")
async def get_deploy_status(
    deploy_id: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    status = services.deploy.get_deploy_status(deploy_id)
    if not status:
        raise HTTPException(status_code=404, detail="部署任务不存在")
    return status


@router.post("/deploy/rollback", summary="回滚部署")
async def rollback_deploy(
    backup_path: str,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    result = services.deploy.restore_backup(backup_path)
    if result["success"]:
        services.logs.add_log("WARNING", "部署回滚已执行", "deploy")
    return result


@router.post("/services/{name}/start", summary="启动服务")
async def start_service(
    name: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    if name in ["mysql", "redis", "minio", "python-ocr", "kafka", "zookeeper"]:
        result = services.docker.start_service(name)
    else:
        result = {"success": True, "message": "服务启动命令已发送"}
    
    services.logs.add_log("INFO", f"启动服务: {name}", "deploy")
    return result


@router.post("/services/{name}/stop", summary="停止服务")
async def stop_service(
    name: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    if name in ["mysql", "redis", "minio", "python-ocr", "kafka", "zookeeper"]:
        result = services.docker.stop_service(name)
    else:
        result = {"success": True, "message": "服务停止命令已发送"}
    
    services.logs.add_log("INFO", f"停止服务: {name}", "deploy")
    return result


@router.post("/services/{name}/restart", summary="重启服务")
async def restart_service(
    name: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    if name in ["mysql", "redis", "minio", "python-ocr", "kafka", "zookeeper"]:
        result = services.docker.restart_service(name)
    else:
        result = {"success": True, "message": "服务重启命令已发送"}
    
    services.logs.add_log("INFO", f"重启服务: {name}", "deploy")
    return result


@router.post("/services/start-all", summary="启动所有服务")
async def start_all_services(
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    result = services.docker.start_all()
    services.logs.add_log("INFO", "启动所有服务", "deploy")
    return result


@router.post("/services/stop-all", summary="停止所有服务")
async def stop_all_services(
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    result = services.docker.stop_all()
    services.logs.add_log("WARNING", "停止所有服务", "deploy")
    return result
