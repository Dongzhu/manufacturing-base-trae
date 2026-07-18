import asyncio
import json
from typing import Any, Optional
from fastapi import APIRouter, Depends, Query, WebSocket, WebSocketDisconnect
from fastapi.responses import PlainTextResponse, Response
from app.api.deps import get_current_user, get_services

router = APIRouter(prefix="/api/logs", tags=["日志"])


@router.get("", summary="查询日志")
async def get_logs(
    level: Optional[str] = Query(default=None),
    service: Optional[str] = Query(default=None),
    keyword: Optional[str] = Query(default=None),
    limit: int = Query(default=100, ge=1, le=1000),
    since_minutes: Optional[int] = Query(default=None),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    logs = services.logs.get_logs(
        level=level,
        service=service,
        keyword=keyword,
        limit=limit,
        since_minutes=since_minutes
    )
    return {"logs": logs, "count": len(logs)}


@router.get("/stats", summary="日志统计")
async def get_log_stats(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    return services.logs.get_stats()


@router.get("/files", summary="日志文件列表")
async def get_log_files(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    files = services.logs.get_log_files()
    return {"files": files, "count": len(files)}


@router.get("/export", summary="导出日志")
async def export_logs(
    format: str = Query(default="text", pattern="^(text|json|csv)$"),
    level: Optional[str] = Query(default=None),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    content = services.logs.export_logs(fmt=format, level=level)
    
    media_types = {
        "text": "text/plain",
        "json": "application/json",
        "csv": "text/csv"
    }
    extensions = {
        "text": "log",
        "json": "json",
        "csv": "csv"
    }
    
    return Response(
        content=content,
        media_type=media_types[format],
        headers={
            "Content-Disposition": f"attachment; filename=devops-logs.{extensions[format]}"
        }
    )


@router.delete("/cleanup", summary="清理日志")
async def cleanup_logs(
    days: int = Query(default=30, ge=1, le=365),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    result = services.logs.cleanup_old_logs(days=days)
    services.logs.add_log("INFO", f"清理了{result['removed_entries']}条旧日志", "logs")
    return result


@router.websocket("/stream")
async def websocket_log_stream(websocket: WebSocket, token: Optional[str] = Query(default=None)):
    from app.core.security import decode_token, get_user_by_username

    if not token:
        auth_header = websocket.headers.get("authorization", "")
        if auth_header.lower().startswith("bearer "):
            token = auth_header[7:]

    if not token:
        await websocket.close(code=1008, reason="未提供认证凭证")
        return

    username = decode_token(token)
    if not username:
        await websocket.close(code=1008, reason="无效的认证凭证或已过期")
        return

    user = get_user_by_username(username)
    if not user or not user.get("is_active", True):
        await websocket.close(code=1008, reason="用户不存在或已被禁用")
        return

    await websocket.accept()

    try:
        while True:
            services = get_services()
            logs = services.logs.get_logs(limit=10)

            await websocket.send_json({
                "type": "logs",
                "data": logs,
                "timestamp": asyncio.get_event_loop().time()
            })

            await asyncio.sleep(2)
    except WebSocketDisconnect:
        pass
    except Exception:
        pass
