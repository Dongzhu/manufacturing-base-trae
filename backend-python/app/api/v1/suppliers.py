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


@router.get("/suppliers")
async def list_suppliers(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Supplier).filter(models.Supplier.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Supplier.name.like(kw), models.Supplier.code.like(kw), models.Supplier.contact.like(kw)))
    if status:
        query = query.filter(models.Supplier.status == status)
    total = query.count()
    items = query.order_by(desc(models.Supplier.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/suppliers/{supplier_id}")
async def get_supplier(
    supplier_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    sup = db.query(models.Supplier).filter(
        models.Supplier.id == supplier_id, models.Supplier.deleted_at.is_(None)
    ).first()
    if not sup:
        raise HTTPException(status_code=404, detail="供应商不存在")
    return make_response(model_to_dict(sup))


@router.post("/suppliers")
async def create_supplier(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    sup = models.Supplier(
        id=str(uuid.uuid4()),
        code=data.get("code", f"SUP-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        name=data.get("name"),
        contact=data.get("contact"),
        phone=data.get("phone"),
        email=data.get("email"),
        address=data.get("address"),
        status=data.get("status", "active"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(sup)
    db.commit()
    db.refresh(sup)
    return make_response(model_to_dict(sup))


@router.put("/suppliers/{supplier_id}")
async def update_supplier(
    supplier_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    sup = db.query(models.Supplier).filter(
        models.Supplier.id == supplier_id, models.Supplier.deleted_at.is_(None)
    ).first()
    if not sup:
        raise HTTPException(status_code=404, detail="供应商不存在")
    for key in ["code", "name", "contact", "phone", "email", "address", "status", "remark"]:
        if key in data:
            setattr(sup, key, data[key])
    sup.updated_by = user.id
    sup.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(sup)
    return make_response(model_to_dict(sup))


@router.delete("/suppliers/{supplier_id}")
async def delete_supplier(
    supplier_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    sup = db.query(models.Supplier).filter(
        models.Supplier.id == supplier_id, models.Supplier.deleted_at.is_(None)
    ).first()
    if not sup:
        raise HTTPException(status_code=404, detail="供应商不存在")
    sup.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")
