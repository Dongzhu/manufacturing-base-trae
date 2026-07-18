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


def require_admin(user: models.User):
    if not hasattr(user, "role") or user.role != "admin":
        if not hasattr(user, "is_admin") or not user.is_admin:
            raise HTTPException(status_code=403, detail="需要管理员权限")
    return user


@router.get("/users")
async def list_users(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    require_admin(user)
    query = db.query(models.User).filter(models.User.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.User.username.like(kw), models.User.real_name.like(kw), models.User.email.like(kw)))
    if status:
        query = query.filter(models.User.status == status)
    total = query.count()
    items = query.order_by(desc(models.User.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.post("/users")
async def create_user(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    require_admin(user)
    new_user = models.User(
        id=str(uuid.uuid4()),
        username=data.get("username"),
        password=data.get("password"),
        real_name=data.get("real_name"),
        email=data.get("email"),
        phone=data.get("phone"),
        role=data.get("role", "user"),
        status=data.get("status", "active"),
        department=data.get("department"),
        created_by=user.id,
    )
    db.add(new_user)
    db.commit()
    db.refresh(new_user)
    result = model_to_dict(new_user)
    result.pop("password", None)
    return make_response(result)


@router.put("/users/{user_id}")
async def update_user(
    user_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    require_admin(user)
    target = db.query(models.User).filter(
        models.User.id == user_id, models.User.deleted_at.is_(None)
    ).first()
    if not target:
        raise HTTPException(status_code=404, detail="用户不存在")
    for key in ["username", "password", "real_name", "email", "phone", "role", "status", "department"]:
        if key in data:
            setattr(target, key, data[key])
    target.updated_by = user.id
    target.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(target)
    result = model_to_dict(target)
    result.pop("password", None)
    return make_response(result)


@router.delete("/users/{user_id}")
async def delete_user(
    user_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    require_admin(user)
    target = db.query(models.User).filter(
        models.User.id == user_id, models.User.deleted_at.is_(None)
    ).first()
    if not target:
        raise HTTPException(status_code=404, detail="用户不存在")
    target.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")


@router.get("/roles")
async def list_roles(
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    require_admin(user)
    roles = [
        {"code": "admin", "name": "管理员"},
        {"code": "manager", "name": "经理"},
        {"code": "engineer", "name": "工程师"},
        {"code": "user", "name": "普通用户"},
    ]
    return make_response(roles)
