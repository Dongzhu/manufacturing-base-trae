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


@router.get("/inventory")
async def list_inventory(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    warehouse_id: Optional[str] = None,
    material_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Inventory).filter(models.Inventory.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Inventory.material_name.like(kw), models.Inventory.material_code.like(kw)))
    if warehouse_id:
        query = query.filter(models.Inventory.warehouse_id == warehouse_id)
    if material_id:
        query = query.filter(models.Inventory.material_id == material_id)
    total = query.count()
    items = query.order_by(desc(models.Inventory.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/warehouses")
async def list_warehouses(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Warehouse).filter(models.Warehouse.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Warehouse.name.like(kw), models.Warehouse.code.like(kw)))
    if status:
        query = query.filter(models.Warehouse.status == status)
    total = query.count()
    items = query.order_by(desc(models.Warehouse.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.post("/inventory/transfer")
async def transfer_inventory(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    from_warehouse_id = data.get("from_warehouse_id")
    to_warehouse_id = data.get("to_warehouse_id")
    material_id = data.get("material_id")
    quantity = float(data.get("quantity", 0))
    remark = data.get("remark")

    if not from_warehouse_id or not to_warehouse_id or not material_id or quantity <= 0:
        raise HTTPException(status_code=400, detail="参数不完整")

    from_inv = db.query(models.Inventory).filter(
        models.Inventory.warehouse_id == from_warehouse_id,
        models.Inventory.material_id == material_id,
        models.Inventory.deleted_at.is_(None)
    ).first()

    if not from_inv or from_inv.quantity < quantity:
        raise HTTPException(status_code=400, detail="库存不足")

    from_inv.quantity -= quantity
    from_inv.updated_by = user.id
    from_inv.updated_at = datetime.utcnow()

    to_inv = db.query(models.Inventory).filter(
        models.Inventory.warehouse_id == to_warehouse_id,
        models.Inventory.material_id == material_id,
        models.Inventory.deleted_at.is_(None)
    ).first()

    if to_inv:
        to_inv.quantity += quantity
        to_inv.updated_by = user.id
        to_inv.updated_at = datetime.utcnow()
    else:
        to_inv = models.Inventory(
            id=str(uuid.uuid4()),
            warehouse_id=to_warehouse_id,
            material_id=material_id,
            material_code=from_inv.material_code,
            material_name=from_inv.material_name,
            spec=from_inv.spec,
            unit=from_inv.unit,
            quantity=quantity,
            created_by=user.id,
        )
        db.add(to_inv)

    out_tx = models.InventoryTransaction(
        id=str(uuid.uuid4()),
        transaction_type="transfer_out",
        warehouse_id=from_warehouse_id,
        material_id=material_id,
        quantity=-quantity,
        related_warehouse_id=to_warehouse_id,
        remark=remark or "库存调拨",
        created_by=user.id,
    )
    db.add(out_tx)

    in_tx = models.InventoryTransaction(
        id=str(uuid.uuid4()),
        transaction_type="transfer_in",
        warehouse_id=to_warehouse_id,
        material_id=material_id,
        quantity=quantity,
        related_warehouse_id=from_warehouse_id,
        remark=remark or "库存调拨",
        created_by=user.id,
    )
    db.add(in_tx)

    db.commit()
    return make_response(message="调拨成功")


@router.get("/inventory/transactions")
async def list_transactions(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    transaction_type: Optional[str] = None,
    warehouse_id: Optional[str] = None,
    material_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.InventoryTransaction).filter(models.InventoryTransaction.deleted_at.is_(None))
    if transaction_type:
        query = query.filter(models.InventoryTransaction.transaction_type == transaction_type)
    if warehouse_id:
        query = query.filter(models.InventoryTransaction.warehouse_id == warehouse_id)
    if material_id:
        query = query.filter(models.InventoryTransaction.material_id == material_id)
    total = query.count()
    items = query.order_by(desc(models.InventoryTransaction.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)
