from fastapi import APIRouter, Depends, Query, HTTPException, UploadFile, File, Form
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, desc
from typing import Optional
import uuid
from datetime import datetime
import os

from app.core.database import get_db
from app.main import make_response, make_page_response, get_current_user, model_to_dict
from app.models import all_models as models

router = APIRouter()

UPLOAD_DIR = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(__file__)))), "uploads", "models")
os.makedirs(UPLOAD_DIR, exist_ok=True)


@router.get("/model-assets")
async def list_model_assets(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    asset_type: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.ModelAsset).filter(models.ModelAsset.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.ModelAsset.name.like(kw), models.ModelAsset.code.like(kw)))
    if asset_type:
        query = query.filter(models.ModelAsset.asset_type == asset_type)
    total = query.count()
    items = query.order_by(desc(models.ModelAsset.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/model-assets/{asset_id}")
async def get_model_asset(
    asset_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    asset = db.query(models.ModelAsset).filter(
        models.ModelAsset.id == asset_id, models.ModelAsset.deleted_at.is_(None)
    ).first()
    if not asset:
        raise HTTPException(status_code=404, detail="模型资产不存在")
    return make_response(model_to_dict(asset))


@router.post("/model-assets")
async def create_model_asset(
    name: str = Form(...),
    code: Optional[str] = Form(None),
    asset_type: Optional[str] = Form("model"),
    file: Optional[UploadFile] = File(None),
    remark: Optional[str] = Form(None),
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    file_path = None
    file_size = None
    file_ext = None

    if file:
        file_ext = os.path.splitext(file.filename)[1] if file.filename else ""
        file_name = f"{uuid.uuid4()}{file_ext}"
        file_path = os.path.join(UPLOAD_DIR, file_name)
        content = await file.read()
        with open(file_path, "wb") as f:
            f.write(content)
        file_size = len(content)
        file_path = f"/uploads/models/{file_name}"

    asset = models.ModelAsset(
        id=str(uuid.uuid4()),
        code=code or f"MDL-{datetime.now().strftime('%Y%m%d%H%M%S')}",
        name=name,
        asset_type=asset_type,
        file_path=file_path,
        file_name=file.filename if file else None,
        file_ext=file_ext,
        file_size=file_size,
        remark=remark,
        created_by=user.id,
    )
    db.add(asset)
    db.commit()
    db.refresh(asset)
    return make_response(model_to_dict(asset))


@router.put("/model-assets/{asset_id}")
async def update_model_asset(
    asset_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    asset = db.query(models.ModelAsset).filter(
        models.ModelAsset.id == asset_id, models.ModelAsset.deleted_at.is_(None)
    ).first()
    if not asset:
        raise HTTPException(status_code=404, detail="模型资产不存在")
    for key in ["code", "name", "asset_type", "file_path", "file_name", "file_ext", "file_size", "remark"]:
        if key in data:
            setattr(asset, key, data[key])
    asset.updated_by = user.id
    asset.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(asset)
    return make_response(model_to_dict(asset))


@router.delete("/model-assets/{asset_id}")
async def delete_model_asset(
    asset_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    asset = db.query(models.ModelAsset).filter(
        models.ModelAsset.id == asset_id, models.ModelAsset.deleted_at.is_(None)
    ).first()
    if not asset:
        raise HTTPException(status_code=404, detail="模型资产不存在")
    asset.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")


@router.get("/bom-items/{item_id}/model")
async def get_bom_item_model(
    item_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    item = db.query(models.BOMItem).filter(
        models.BOMItem.id == item_id, models.BOMItem.deleted_at.is_(None)
    ).first()
    if not item:
        raise HTTPException(status_code=404, detail="BOM项不存在")
    if not item.model_asset_id:
        return make_response(None)
    asset = db.query(models.ModelAsset).filter(
        models.ModelAsset.id == item.model_asset_id, models.ModelAsset.deleted_at.is_(None)
    ).first()
    return make_response(model_to_dict(asset) if asset else None)


@router.put("/bom-items/{item_id}/model")
async def bind_bom_item_model(
    item_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    item = db.query(models.BOMItem).filter(
        models.BOMItem.id == item_id, models.BOMItem.deleted_at.is_(None)
    ).first()
    if not item:
        raise HTTPException(status_code=404, detail="BOM项不存在")
    model_asset_id = data.get("model_asset_id")
    item.model_asset_id = model_asset_id
    item.updated_by = user.id
    item.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(item)
    return make_response(model_to_dict(item))


@router.delete("/bom-items/{item_id}/model")
async def unbind_bom_item_model(
    item_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    item = db.query(models.BOMItem).filter(
        models.BOMItem.id == item_id, models.BOMItem.deleted_at.is_(None)
    ).first()
    if not item:
        raise HTTPException(status_code=404, detail="BOM项不存在")
    item.model_asset_id = None
    item.updated_by = user.id
    item.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(item)
    return make_response(model_to_dict(item))
