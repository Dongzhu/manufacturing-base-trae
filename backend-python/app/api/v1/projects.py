from fastapi import APIRouter, Depends, Query, HTTPException
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, desc
from typing import Optional
import uuid
from datetime import datetime

from app.core.database import get_db
from app.main import make_response, make_page_response, get_current_user, model_to_dict
from app.models import all_models as models

router = APIRouter()


@router.get("/projects")
async def list_projects(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Project).filter(models.Project.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Project.name.like(kw), models.Project.code.like(kw)))
    if status:
        query = query.filter(models.Project.status == status)
    total = query.count()
    items = query.order_by(desc(models.Project.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/projects/{project_id}")
async def get_project(
    project_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    proj = db.query(models.Project).filter(
        models.Project.id == project_id, models.Project.deleted_at.is_(None)
    ).first()
    if not proj:
        raise HTTPException(status_code=404, detail="项目不存在")
    return make_response(model_to_dict(proj))


@router.post("/projects")
async def create_project(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    proj = models.Project(
        id=str(uuid.uuid4()),
        name=data.get("name"),
        code=data.get("code", f"PRJ-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        project_type=data.get("project_type", "power_surveillance"),
        customer_id=data.get("customer_id"),
        status=data.get("status", "planning"),
        priority=data.get("priority", "medium"),
        budget=float(data.get("budget", 0)),
        description=data.get("description"),
        remark=data.get("remark"),
        location=data.get("location"),
        created_by=user.id,
    )
    db.add(proj)
    db.commit()
    db.refresh(proj)

    proj_bom = models.BOM(
        id=str(uuid.uuid4()),
        bom_no=f"BOM-PRJ-{proj.code}",
        name=f"{proj.name}-项目BOM",
        bom_type="project",
        project_id=proj.id,
        status="active",
        version="1.0",
        level=0,
        is_primary=True,
        created_by=user.id,
    )
    db.add(proj_bom)
    db.commit()

    return make_response(model_to_dict(proj))


@router.put("/projects/{project_id}")
async def update_project(
    project_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    proj = db.query(models.Project).filter(
        models.Project.id == project_id, models.Project.deleted_at.is_(None)
    ).first()
    if not proj:
        raise HTTPException(status_code=404, detail="项目不存在")
    for key in ["name", "code", "project_type", "customer_id", "status", "priority", "budget", "description", "remark", "location"]:
        if key in data:
            setattr(proj, key, data[key])
    proj.updated_by = user.id
    proj.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(proj)
    return make_response(model_to_dict(proj))


@router.delete("/projects/{project_id}")
async def delete_project(
    project_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    proj = db.query(models.Project).filter(
        models.Project.id == project_id, models.Project.deleted_at.is_(None)
    ).first()
    if not proj:
        raise HTTPException(status_code=404, detail="项目不存在")
    proj.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")
