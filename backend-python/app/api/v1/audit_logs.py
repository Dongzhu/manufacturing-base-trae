from fastapi import APIRouter, Depends, Query, HTTPException
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, desc
from typing import Optional
import uuid
from datetime import datetime
import json

from app.core.database import get_db
from app.main import make_response, make_page_response, get_current_user, model_to_dict
from app.models import all_models as models

router = APIRouter()


@router.get("/audit-logs")
async def list_audit_logs(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    action: Optional[str] = None,
    entity_type: Optional[str] = None,
    user_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.AuditLog).filter(models.AuditLog.deleted_at.is_(None))
    if action:
        query = query.filter(models.AuditLog.action == action)
    if entity_type:
        query = query.filter(models.AuditLog.entity_type == entity_type)
    if user_id:
        query = query.filter(models.AuditLog.user_id == user_id)
    total = query.count()
    items = query.order_by(desc(models.AuditLog.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.post("/audit-logs/snapshots")
async def create_snapshot(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    entity_type = data.get("entity_type")
    entity_id = data.get("entity_id")
    snapshot_data = data.get("data", {})

    snapshot_id = str(uuid.uuid4())
    count = 0

    if entity_type and entity_id:
        log = models.AuditLog(
            id=str(uuid.uuid4()),
            action="snapshot",
            entity_type=entity_type,
            entity_id=entity_id,
            snapshot_id=snapshot_id,
            snapshot_data=json.dumps(snapshot_data, ensure_ascii=False) if isinstance(snapshot_data, dict) else str(snapshot_data),
            remark=data.get("remark", "快照创建"),
            created_by=user.id,
        )
        db.add(log)
        count = 1
    else:
        model_map = {
            "project": models.Project,
            "bom": models.BOM,
            "material": models.Material,
            "customer": models.Customer,
            "supplier": models.Supplier,
            "contract": models.Contract,
        }
        for etype, model in model_map.items():
            records = db.query(model).filter(model.deleted_at.is_(None)).all()
            for record in records:
                log = models.AuditLog(
                    id=str(uuid.uuid4()),
                    action="snapshot",
                    entity_type=etype,
                    entity_id=record.id,
                    snapshot_id=snapshot_id,
                    snapshot_data=json.dumps(model_to_dict(record), ensure_ascii=False),
                    remark="批量快照",
                    created_by=user.id,
                )
                db.add(log)
                count += 1

    db.commit()
    return make_response({"snapshot_id": snapshot_id, "count": count})


@router.get("/audit-logs/snapshots")
async def list_snapshots(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.AuditLog.snapshot_id, func.count(models.AuditLog.id).label("count"), func.max(models.AuditLog.created_at).label("created_at"), models.AuditLog.created_by).filter(
        models.AuditLog.action == "snapshot",
        models.AuditLog.deleted_at.is_(None),
        models.AuditLog.snapshot_id.isnot(None)
    ).group_by(models.AuditLog.snapshot_id, models.AuditLog.created_by)
    total = query.count()
    snapshot_records = query.order_by(desc(func.max(models.AuditLog.created_at))).offset((page - 1) * page_size).limit(page_size).all()
    result = []
    for record in snapshot_records:
        creator = db.query(models.User).filter(models.User.id == record.created_by).first()
        result.append({
            "snapshot_id": record.snapshot_id,
            "count": record.count,
            "created_at": record.created_at.isoformat() if record.created_at else None,
            "created_by": record.created_by,
            "created_by_name": creator.real_name if creator else (creator.username if creator else None),
        })
    return make_page_response(result, total, page, page_size)
