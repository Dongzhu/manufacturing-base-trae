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


@router.get("/contracts")
async def list_contracts(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    customer_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.Contract).filter(models.Contract.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.Contract.contract_no.like(kw), models.Contract.name.like(kw)))
    if status:
        query = query.filter(models.Contract.status == status)
    if customer_id:
        query = query.filter(models.Contract.customer_id == customer_id)
    total = query.count()
    items = query.order_by(desc(models.Contract.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/contracts/{contract_id}")
async def get_contract(
    contract_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    contract = db.query(models.Contract).filter(
        models.Contract.id == contract_id, models.Contract.deleted_at.is_(None)
    ).first()
    if not contract:
        raise HTTPException(status_code=404, detail="合同不存在")
    return make_response(model_to_dict(contract))


@router.post("/contracts")
async def create_contract(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    contract = models.Contract(
        id=str(uuid.uuid4()),
        contract_no=data.get("contract_no", f"CTR-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        name=data.get("name"),
        customer_id=data.get("customer_id"),
        contract_type=data.get("contract_type", "sales"),
        amount=float(data.get("amount", 0)),
        status=data.get("status", "draft"),
        sign_date=data.get("sign_date"),
        start_date=data.get("start_date"),
        end_date=data.get("end_date"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(contract)
    db.commit()
    db.refresh(contract)
    return make_response(model_to_dict(contract))


@router.put("/contracts/{contract_id}")
async def update_contract(
    contract_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    contract = db.query(models.Contract).filter(
        models.Contract.id == contract_id, models.Contract.deleted_at.is_(None)
    ).first()
    if not contract:
        raise HTTPException(status_code=404, detail="合同不存在")
    for key in ["contract_no", "name", "customer_id", "contract_type", "amount", "status", "sign_date", "start_date", "end_date", "remark"]:
        if key in data:
            setattr(contract, key, data[key])
    contract.updated_by = user.id
    contract.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(contract)
    return make_response(model_to_dict(contract))


@router.delete("/contracts/{contract_id}")
async def delete_contract(
    contract_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    contract = db.query(models.Contract).filter(
        models.Contract.id == contract_id, models.Contract.deleted_at.is_(None)
    ).first()
    if not contract:
        raise HTTPException(status_code=404, detail="合同不存在")
    contract.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")
