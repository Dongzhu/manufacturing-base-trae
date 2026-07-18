from typing import Any, Dict, List
from fastapi import APIRouter, Depends, HTTPException
from pydantic import BaseModel
from app.api.deps import get_current_user, get_services, get_current_active_superuser

router = APIRouter(prefix="/api/projects", tags=["项目管理"])


class ProjectCreate(BaseModel):
    id: str
    name: str
    root_path: str = "../"
    type: str = "docker-compose"
    description: str = ""


class ProjectUpdate(BaseModel):
    name: str = None
    root_path: str = None
    type: str = None
    description: str = None


class ServiceAdd(BaseModel):
    name: str
    type: str = "service"
    port: int = None
    description: str = ""


@router.get("", summary="项目列表")
async def list_projects(
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    projects = services.projects.list_projects()
    return {"projects": projects, "count": len(projects)}


@router.get("/{project_id}", summary="项目详情")
async def get_project(
    project_id: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    project = services.projects.get_project(project_id)
    if not project:
        raise HTTPException(status_code=404, detail="项目不存在")
    return project


@router.post("", summary="创建项目")
async def create_project(
    project_data: ProjectCreate,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    try:
        project = services.projects.create_project(project_data.model_dump())
        services.logs.add_log("INFO", f"创建项目: {project['name']}", "projects")
        return project
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))


@router.put("/{project_id}", summary="更新项目")
async def update_project(
    project_id: str,
    project_data: ProjectUpdate,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    update_dict = {k: v for k, v in project_data.model_dump().items() if v is not None}
    project = services.projects.update_project(project_id, update_dict)
    if not project:
        raise HTTPException(status_code=404, detail="项目不存在")
    services.logs.add_log("INFO", f"更新项目: {project_id}", "projects")
    return project


@router.delete("/{project_id}", summary="删除项目")
async def delete_project(
    project_id: str,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    success = services.projects.delete_project(project_id)
    if not success:
        raise HTTPException(status_code=404, detail="项目不存在")
    services.logs.add_log("WARNING", f"删除项目: {project_id}", "projects")
    return {"success": True}


@router.get("/{project_id}/services", summary="项目服务列表")
async def list_project_services(
    project_id: str,
    current_user: dict = Depends(get_current_user),
    services=Depends(get_services)
) -> Any:
    service_list = services.projects.list_services(project_id)
    health = services.monitor.check_service_health(service_list)
    return {"services": health, "count": len(health)}


@router.post("/{project_id}/services", summary="添加服务")
async def add_service(
    project_id: str,
    service_data: ServiceAdd,
    current_user: dict = Depends(get_current_active_superuser),
    services=Depends(get_services)
) -> Any:
    service = services.projects.add_service(project_id, service_data.model_dump())
    if not service:
        raise HTTPException(status_code=404, detail="项目不存在")
    return service
