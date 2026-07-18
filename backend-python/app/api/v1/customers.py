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


@router.get("/customers")
async def list_customers(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Customer).filter(models.Customer.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Customer.name.like(kw), models.Customer.code.like(kw), models.Customer.contact.like(kw)))
    if status:
        query = query.filter(models.Customer.status == status)
    total = query.count()
    items = query.order_by(desc(models.Customer.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/customers/{customer_id}")
async def get_customer(
    customer_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    cust = db.query(models.Customer).filter(
        models.Customer.id == customer_id, models.Customer.deleted_at.is_(None)
    ).first()
    if not cust:
        raise HTTPException(status_code=404, detail="客户不存在")
    return make_response(model_to_dict(cust))


@router.post("/customers")
async def create_customer(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    cust = models.Customer(
        id=str(uuid.uuid4()),
        code=data.get("code", f"CUS-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        name=data.get("name"),
        contact=data.get("contact"),
        phone=data.get("phone"),
        email=data.get("email"),
        address=data.get("address"),
        status=data.get("status", "active"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(cust)
    db.commit()
    db.refresh(cust)
    return make_response(model_to_dict(cust))


@router.put("/customers/{customer_id}")
async def update_customer(
    customer_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    cust = db.query(models.Customer).filter(
        models.Customer.id == customer_id, models.Customer.deleted_at.is_(None)
    ).first()
    if not cust:
        raise HTTPException(status_code=404, detail="客户不存在")
    for key in ["code", "name", "contact", "phone", "email", "address", "status", "remark"]:
        if key in data:
            setattr(cust, key, data[key])
    cust.updated_by = user.id
    cust.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(cust)
    return make_response(model_to_dict(cust))


@router.delete("/customers/{customer_id}")
async def delete_customer(
    customer_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    cust = db.query(models.Customer).filter(
        models.Customer.id == customer_id, models.Customer.deleted_at.is_(None)
    ).first()
    if not cust:
        raise HTTPException(status_code=404, detail="客户不存在")
    cust.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")
