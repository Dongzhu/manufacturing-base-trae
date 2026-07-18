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


def build_bom_tree(items: List[models.BOMItem], parent_id: Optional[str] = None) -> List[dict]:
    tree = []
    children = [item for item in items if item.parent_id == parent_id]
    for child in children:
        node = model_to_dict(child)
        node["children"] = build_bom_tree(items, child.id)
        tree.append(node)
    return tree


@router.get("/boms")
async def list_boms(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    status: Optional[str] = None,
    project_id: Optional[str] = None,
    batch_id: Optional[str] = None,
    product_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    query = db.query(models.BOM).filter(models.BOM.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(models.BOM.name.like(kw), models.BOM.bom_no.like(kw)))
    if status:
        query = query.filter(models.BOM.status == status)
    if project_id:
        query = query.filter(models.BOM.project_id == project_id)
    if batch_id:
        query = query.filter(models.BOM.batch_id == batch_id)
    if product_id:
        query = query.filter(models.BOM.product_id == product_id)
    total = query.count()
    items = query.order_by(desc(models.BOM.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.get("/boms/{bom_id}")
async def get_bom(
    bom_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    bom = db.query(models.BOM).filter(
        models.BOM.id == bom_id, models.BOM.deleted_at.is_(None)
    ).first()
    if not bom:
        raise HTTPException(status_code=404, detail="BOM不存在")
    result = model_to_dict(bom)
    bom_items = db.query(models.BOMItem).filter(
        models.BOMItem.bom_id == bom_id, models.BOMItem.deleted_at.is_(None)
    ).all()
    result["items"] = [model_to_dict(i) for i in bom_items]
    return make_response(result)


@router.get("/bom-scope/project/{projectId}/tree")
async def get_bom_tree(
    projectId: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    bom = db.query(models.BOM).filter(
        models.BOM.project_id == projectId,
        models.BOM.bom_type == "project",
        models.BOM.deleted_at.is_(None)
    ).first()
    if not bom:
        raise HTTPException(status_code=404, detail="项目BOM不存在")
    bom_items = db.query(models.BOMItem).filter(
        models.BOMItem.bom_id == bom.id, models.BOMItem.deleted_at.is_(None)
    ).all()
    tree = build_bom_tree(bom_items)
    result = model_to_dict(bom)
    result["tree"] = tree
    return make_response(result)


@router.post("/boms")
async def create_bom(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    bom = models.BOM(
        id=str(uuid.uuid4()),
        bom_no=data.get("bom_no", f"BOM-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        name=data.get("name"),
        bom_type=data.get("bom_type", "product"),
        project_id=data.get("project_id"),
        batch_id=data.get("batch_id"),
        product_id=data.get("product_id"),
        status=data.get("status", "draft"),
        version=data.get("version", "1.0"),
        level=data.get("level", 0),
        is_primary=data.get("is_primary", False),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(bom)
    db.commit()
    db.refresh(bom)
    return make_response(model_to_dict(bom))


@router.put("/boms/{bom_id}")
async def update_bom(
    bom_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    bom = db.query(models.BOM).filter(
        models.BOM.id == bom_id, models.BOM.deleted_at.is_(None)
    ).first()
    if not bom:
        raise HTTPException(status_code=404, detail="BOM不存在")
    for key in ["bom_no", "name", "bom_type", "project_id", "batch_id", "product_id", "status", "version", "level", "is_primary", "remark"]:
        if key in data:
            setattr(bom, key, data[key])
    bom.updated_by = user.id
    bom.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(bom)
    return make_response(model_to_dict(bom))


@router.delete("/boms/{bom_id}")
async def delete_bom(
    bom_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    bom = db.query(models.BOM).filter(
        models.BOM.id == bom_id, models.BOM.deleted_at.is_(None)
    ).first()
    if not bom:
        raise HTTPException(status_code=404, detail="BOM不存在")
    bom.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")


@router.get("/boms/{bom_id}/items")
async def list_bom_items(
    bom_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    items = db.query(models.BOMItem).filter(
        models.BOMItem.bom_id == bom_id, models.BOMItem.deleted_at.is_(None)
    ).all()
    return make_response([model_to_dict(i) for i in items])


@router.post("/boms/{bom_id}/items")
async def create_bom_item(
    bom_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    item = models.BOMItem(
        id=str(uuid.uuid4()),
        bom_id=bom_id,
        parent_id=data.get("parent_id"),
        material_id=data.get("material_id"),
        item_code=data.get("item_code"),
        item_name=data.get("item_name"),
        item_type=data.get("item_type", "material"),
        quantity=float(data.get("quantity", 1)),
        unit=data.get("unit"),
        level=data.get("level", 0),
        sort_order=data.get("sort_order", 0),
        model_asset_id=data.get("model_asset_id"),
        remark=data.get("remark"),
        created_by=user.id,
    )
    db.add(item)
    db.commit()
    db.refresh(item)
    return make_response(model_to_dict(item))


@router.put("/bom-items/{item_id}")
async def update_bom_item(
    item_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    item = db.query(models.BOMItem).filter(
        models.BOMItem.id == item_id, models.BOMItem.deleted_at.is_(None)
    ).first()
    if not item:
        raise HTTPException(status_code=404, detail="BOM物料不存在")
    for key in ["parent_id", "material_id", "item_code", "item_name", "item_type", "quantity", "unit", "level", "sort_order", "model_asset_id", "remark"]:
        if key in data:
            setattr(item, key, data[key])
    item.updated_by = user.id
    item.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(item)
    return make_response(model_to_dict(item))


@router.delete("/bom-items/{item_id}")
async def delete_bom_item(
    item_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    item = db.query(models.BOMItem).filter(
        models.BOMItem.id == item_id, models.BOMItem.deleted_at.is_(None)
    ).first()
    if not item:
        raise HTTPException(status_code=404, detail="BOM物料不存在")
    item.deleted_at = datetime.utcnow()
    db.commit()
    return make_response(message="删除成功")


@router.post("/boms/ensure-project")
async def ensure_project_bom(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    project_id = data.get("project_id")
    if not project_id:
        raise HTTPException(status_code=400, detail="project_id是必填项")
    project = db.query(models.Project).filter(
        models.Project.id == project_id, models.Project.deleted_at.is_(None)
    ).first()
    if not project:
        raise HTTPException(status_code=404, detail="项目不存在")
    bom = db.query(models.BOM).filter(
        models.BOM.project_id == project_id,
        models.BOM.bom_type == "project",
        models.BOM.deleted_at.is_(None)
    ).first()
    if not bom:
        bom = models.BOM(
            id=str(uuid.uuid4()),
            bom_no=f"BOM-PRJ-{project.code}",
            name=f"{project.name}-项目BOM",
            bom_type="project",
            project_id=project.id,
            status="active",
            version="1.0",
            level=0,
            is_primary=True,
            created_by=user.id,
        )
        db.add(bom)
        db.commit()
        db.refresh(bom)
    return make_response(model_to_dict(bom))
