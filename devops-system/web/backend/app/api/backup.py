from typing import Any
from fastapi import APIRouter, Depends, HTTPException, Query
from fastapi.responses import Response
from pydantic import BaseModel
from app.api.deps import get_current_user, get_services, get_current_active_superuser

router = APIRouter(prefix="/api/backup", tags=["备份"])


class RestoreRequest(BaseModel):
    backup_path: str
    confirm: bool = False


@router.post("/db", summary="备份数据库")
async def backup_db(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    services.logs.add_log("INFO", "开始数据库备份", "backup")
    return {"success": True, "message": "数据库备份功能（需要Docker运行时）"}


@router.post("/full", summary="全量备份")
async def backup_full(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    result = services.deploy.create_backup("full")
    if result["success"]:
        services.logs.add_log("INFO", f"全量备份完成: {result['backup']['id']}", "backup")
    return result


@router.get("/list", summary="备份列表")
async def list_backups(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    backups = services.deploy.list_backups()
    return {"backups": backups, "count": len(backups)}


@router.post("/restore", summary="恢复备份")
async def restore_backup(
    request: RestoreRequest,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    if not request.confirm:
        raise HTTPException(status_code=400, detail="需要confirm=true确认恢复操作")
    
    result = services.deploy.restore_backup(request.backup_path)
    if result["success"]:
        services.logs.add_log("WARNING", f"备份恢复: {request.backup_path}", "backup")
    return result


@router.delete("/{backup_id}", summary="删除备份")
async def delete_backup(
    backup_id: str,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    result = services.deploy.delete_backup(backup_id)
    return result
