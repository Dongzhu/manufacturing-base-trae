from fastapi import APIRouter, Depends, Query, HTTPException
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, desc
from typing import Optional, List
import uuid
from datetime import datetime

from app.core.database import get_db
from app.main import make_response, make_page_response, get_current_user, model_to_dict
from app.models import all_models as models

router = APIRouter()


@router.get("/purchase-orders")
async def list_purchase_orders(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    supplier_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.PurchaseOrder).filter(models.PurchaseOrder.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.PurchaseOrder.order_no.like(kw)))
    if status:
        query = query.filter(models.PurchaseOrder.status == status)
    if supplier_id:
        query = query.filter(models.PurchaseOrder.supplier_id == supplier_id)
    total = query.count()
    items = query.order_by(desc(models.PurchaseOrder.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/purchase-orders/{order_id}")
async def get_purchase_order(
    order_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = db.query(models.PurchaseOrder).filter(
        models.PurchaseOrder.id == order_id, models.PurchaseOrder.deleted_at.is_(None)
    ).first()
    if not order:
        raise HTTPException(status_code=404, detail="采购订单不存在")
    result = model_to_dict(order)
    order_items = db.query(models.PurchaseOrderItem).filter(
        models.PurchaseOrderItem.order_id == order_id, models.PurchaseOrderItem.deleted_at.is_(None)
    ).all()
    result["items"] = [model_to_dict(i) for i in order_items]
    return make_response(result)


@router.post("/purchase-orders")
async def create_purchase_order(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = models.PurchaseOrder(
        id=str(uuid.uuid4()),
        order_no=data.get("order_no", f"PO-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        supplier_id=data.get("supplier_id"),
        project_id=data.get("project_id"),
        total_amount=float(data.get("total_amount", 0)),
        status=data.get("status", "draft"),
        order_date=data.get("order_date"),
        expected_date=data.get("expected_date"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(order)
    db.flush()

    items = data.get("items", [])
    for item_data in items:
        item = models.PurchaseOrderItem(
            id=str(uuid.uuid4()),
            order_id=order.id,
            material_id=item_data.get("material_id"),
            material_name=item_data.get("material_name"),
            spec=item_data.get("spec"),
            unit=item_data.get("unit"),
            quantity=float(item_data.get("quantity", 1)),
            price=float(item_data.get("price", 0)),
            amount=float(item_data.get("amount", 0)),
            remark=item_data.get("remark"),
            created_by=user.id,
        )
        db.add(item)

    db.commit()
    db.refresh(order)
    order_items = db.query(models.PurchaseOrderItem).filter(
        models.PurchaseOrderItem.order_id == order.id
    ).all()
    result = model_to_dict(order)
    result["items"] = [model_to_dict(i) for i in order_items]
    return make_response(result)


@router.put("/purchase-orders/{order_id}")
async def update_purchase_order(
    order_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = db.query(models.PurchaseOrder).filter(
        models.PurchaseOrder.id == order_id, models.PurchaseOrder.deleted_at.is_(None)
    ).first()
    if not order:
        raise HTTPException(status_code=404, detail="采购订单不存在")
    for key in ["order_no", "supplier_id", "project_id", "total_amount", "status", "order_date", "expected_date", "remark"]:
        if key in data:
            setattr(order, key, data[key])
    order.updated_by = user.id
    order.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(order)
    return make_response(model_to_dict(order))


@router.delete("/purchase-orders/{order_id}")
async def delete_purchase_order(
    order_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    order = db.query(models.PurchaseOrder).filter(
        models.PurchaseOrder.id == order_id, models.PurchaseOrder.deleted_at.is_(None)
    ).first()
    if not order:
        raise HTTPException(status_code=404, detail="采购订单不存在")
    order.deleted_at = datetime.utcnow()
    db.query(models.PurchaseOrderItem).filter(
        models.PurchaseOrderItem.order_id == order_id,
        models.PurchaseOrderItem.deleted_at.is_(None)
    ).update({"deleted_at": datetime.utcnow()})
    db.commit()
    return make_response(message="删除成功")
