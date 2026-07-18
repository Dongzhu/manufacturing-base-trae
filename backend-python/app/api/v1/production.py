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


@router.get("/production-orders")
async def list_production_orders(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    project_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.ProductionOrder).filter(models.ProductionOrder.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.ProductionOrder.order_no.like(kw), models.ProductionOrder.product_name.like(kw)))
    if status:
        query = query.filter(models.ProductionOrder.status == status)
    if project_id:
        query = query.filter(models.ProductionOrder.project_id == project_id)
    total = query.count()
    items = query.order_by(desc(models.ProductionOrder.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/production-orders/{order_id}")
async def get_production_order(
    order_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = db.query(models.ProductionOrder).filter(
        models.ProductionOrder.id == order_id, models.ProductionOrder.deleted_at.is_(None)
    ).first()
    if not order:
        raise HTTPException(status_code=404, detail="生产订单不存在")
    return make_response(model_to_dict(order))


@router.post("/production-orders")
async def create_production_order(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = models.ProductionOrder(
        id=str(uuid.uuid4()),
        order_no=data.get("order_no", f"MO-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        project_id=data.get("project_id"),
        bom_id=data.get("bom_id"),
        product_name=data.get("product_name"),
        quantity=int(data.get("quantity", 1)),
        completed_quantity=int(data.get("completed_quantity", 0)),
        status=data.get("status", "planned"),
        planned_start=data.get("planned_start"),
        planned_end=data.get("planned_end"),
        actual_start=data.get("actual_start"),
        actual_end=data.get("actual_end"),
        priority=data.get("priority", "medium"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(order)
    db.commit()
    db.refresh(order)
    return make_response(model_to_dict(order))


@router.put("/production-orders/{order_id}")
async def update_production_order(
    order_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = db.query(models.ProductionOrder).filter(
        models.ProductionOrder.id == order_id, models.ProductionOrder.deleted_at.is_(None)
    ).first()
    if not order:
        raise HTTPException(status_code=404, detail="生产订单不存在")
    for key in ["order_no", "project_id", "bom_id", "product_name", "quantity", "completed_quantity", "status", "planned_start", "planned_end", "actual_start", "actual_end", "priority", "remark"]:
        if key in data:
            setattr(order, key, data[key])
    order.updated_by = user.id
    order.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(order)
    return make_response(model_to_dict(order))


@router.delete("/production-orders/{order_id}")
async def delete_production_order(
    order_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = db.query(models.ProductionOrder).filter(
        models.ProductionOrder.id == order_id, models.ProductionOrder.deleted_at.is_(None)
    ).first()
    if not order:
        raise HTTPException(status_code=404, detail="生产订单不存在")
    order.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")
