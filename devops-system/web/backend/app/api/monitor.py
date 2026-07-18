from typing import Any, Dict, List, Optional
from fastapi import APIRouter, Depends, Query
from app.api.deps import get_current_user, get_services

router = APIRouter(prefix="/api", tags=["监控"])


@router.get("/health", summary="健康检查（无需认证）")
async def health_check() -> Any:
    return {"status": "healthy", "service": "devops-system"}


@router.get("/metrics/system", summary="获取系统指标")
async def get_system_metrics(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    metrics = services.monitor.get_system_metrics()
    return metrics


@router.get("/metrics/history", summary="获取历史指标")
async def get_metrics_history(
    minutes: int = Query(default=60, ge=1, le=1440),
    points: int = Query(default=100, ge=10, le=500),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    history = services.monitor.get_metrics_history(minutes=minutes, points=points)
    return {"data": history, "count": len(history)}


@router.get("/services", summary="获取所有服务状态")
async def list_services(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    project = services.projects.get_project("manufacturing-main")
    service_list = project.get("services", []) if project else []
    
    docker_containers = services.docker.list_containers()
    health_results = services.monitor.check_service_health(service_list)
    
    docker_stats = services.docker.get_stats()
    
    for svc in health_results:
        for container in docker_containers:
            if svc["name"] in container.get("name", ""):
                svc["docker_status"] = container.get("status", "")
                svc["ports"] = container.get("ports", "")
                if svc["name"] in docker_stats:
                    svc["stats"] = docker_stats[svc["name"]]
                break
    
    return {
        "services": health_results,
        "docker_containers": docker_containers,
        "total": len(health_results),
        "running": len([s for s in health_results if s["status"] == "running"])
    }


@router.get("/services/{name}", summary="获取单个服务状态")
async def get_service_status(
    name: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    project = services.projects.get_project("manufacturing-main")
    service_list = project.get("services", []) if project else []
    
    svc_info = next((s for s in service_list if s["name"] == name), None)
    if not svc_info:
        return {"name": name, "status": "unknown", "error": "服务未找到"}
    
    port = svc_info.get("port")
    status = "unknown"
    if port:
        status = "running" if services.monitor.check_port("localhost", port) else "stopped"
    
    return {
        "name": name,
        "status": status,
        "info": svc_info,
        "logs": services.docker.get_logs(name, tail=50)
    }


@router.get("/alerts", summary="获取告警列表")
async def get_alerts(
    level: Optional[str] = Query(default=None),
    unacknowledged_only: bool = Query(default=False),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    alerts = services.monitor.get_alerts(level=level, unacknowledged_only=unacknowledged_only)
    return {"alerts": alerts, "count": len(alerts)}


@router.post("/alerts/{alert_id}/acknowledge", summary="确认告警")
async def acknowledge_alert(
    alert_id: int,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    success = services.monitor.acknowledge_alert(alert_id)
    return {"success": success}


@router.get("/processes", summary="获取进程列表")
async def get_processes(
    limit: int = Query(default=20, ge=1, le=100),
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    processes = services.monitor.get_process_list(limit=limit)
    return {"processes": processes, "count": len(processes)}
