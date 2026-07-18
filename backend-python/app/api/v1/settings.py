from fastapi import APIRouter, Depends, Query, HTTPException
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, desc
from typing import Optional, Dict, Any
import uuid
from datetime import datetime
import json

from app.core.database import get_db
from app.main import make_response, make_page_response, get_current_user, model_to_dict
from app.models import all_models as models

router = APIRouter()


@router.get("/settings")
async def get_all_settings(
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    settings = db.query(models.SystemSetting).filter(models.SystemSetting.deleted_at.is_(None)).all()
    result = {}
    for s in settings:
        try:
            val = json.loads(s.setting_value) if s.setting_value.startswith(("{", "[")) else s.setting_value
        except (json.JSONDecodeError, AttributeError):
            val = s.setting_value
        result[s.setting_key] = val
    return make_response(result)


@router.get("/settings/{key}")
async def get_setting(
    key: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    setting = db.query(models.SystemSetting).filter(
        models.SystemSetting.setting_key == key,
        models.SystemSetting.deleted_at.is_(None)
    ).first()
    if not setting:
        raise HTTPException(status_code=404, detail="设置不存在")
    try:
        val = json.loads(setting.setting_value) if setting.setting_value.startswith(("{", "[")) else setting.setting_value
    except (json.JSONDecodeError, AttributeError):
        val = setting.setting_value
    return make_response({"key": setting.setting_key, "value": val, "description": setting.description})


@router.put("/settings/{key}")
async def update_setting(
    key: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    value = data.get("value")
    description = data.get("description")

    setting = db.query(models.SystemSetting).filter(
        models.SystemSetting.setting_key == key,
        models.SystemSetting.deleted_at.is_(None)
    ).first()

    if isinstance(value, (dict, list)):
        setting_value = json.dumps(value, ensure_ascii=False)
    else:
        setting_value = str(value) if value is not None else None

    if setting:
        setting.setting_value = setting_value
        if description is not None:
            setting.description = description
        setting.updated_by = user.id
        setting.updated_at = datetime.utcnow()
    else:
        setting = models.SystemSetting(
            id=str(uuid.uuid4()),
            setting_key=key,
            setting_value=setting_value,
            description=description,
            created_by=user.id,
        )
        db.add(setting)

    db.commit()
    db.refresh(setting)

    try:
        val = json.loads(setting.setting_value) if setting.setting_value.startswith(("{", "[")) else setting.setting_value
    except (json.JSONDecodeError, AttributeError):
        val = setting.setting_value
    return make_response({"key": setting.setting_key, "value": val})
