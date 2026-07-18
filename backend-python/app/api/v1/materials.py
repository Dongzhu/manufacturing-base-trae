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


@router.get("/materials")
async def list_materials(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Material).filter(models.Material.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Material.name.like(kw), models.Material.code.like(kw), models.Material.spec.like(kw)))
    if status:
        query = query.filter(models.Material.status == status)
    total = query.count()
    items = query.order_by(desc(models.Material.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/materials/{material_id}")
async def get_material(
    material_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    mat = db.query(models.Material).filter(
        models.Material.id == material_id, models.Material.deleted_at.is_(None)
    ).first()
    if not mat:
        raise HTTPException(status_code=404, detail="物料不存在")
    return make_response(model_to_dict(mat))


@router.post("/materials")
async def create_material(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    mat = models.Material(
        id=str(uuid.uuid4()),
        code=data.get("code", f"MAT-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        name=data.get("name"),
        category=data.get("category"),
        spec=data.get("spec"),
        unit=data.get("unit"),
        price=float(data.get("price", 0)),
        cost=float(data.get("cost", 0)),
        supplier_id=data.get("supplier_id"),
        status=data.get("status", "active"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(mat)
    db.commit()
    db.refresh(mat)
    return make_response(model_to_dict(mat))


@router.put("/materials/{material_id}")
async def update_material(
    material_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    mat = db.query(models.Material).filter(
        models.Material.id == material_id, models.Material.deleted_at.is_(None)
    ).first()
    if not mat:
        raise HTTPException(status_code=404, detail="物料不存在")
    for key in ["code", "name", "category", "spec", "unit", "price", "cost", "supplier_id", "status", "remark"]:
        if key in data:
            setattr(mat, key, data[key])
    mat.updated_by = user.id
    mat.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(mat)
    return make_response(model_to_dict(mat))


@router.delete("/materials/{material_id}")
async def delete_material(
    material_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    mat = db.query(models.Material).filter(
        models.Material.id == material_id, models.Material.deleted_at.is_(None)
    ).first()
    if not mat:
        raise HTTPException(status_code=404, detail="物料不存在")
    mat.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")
