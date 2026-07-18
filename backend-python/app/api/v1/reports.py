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


def get_report_template_model():
    if hasattr(models, "ReportTemplate"):
        return models.ReportTemplate
    return None


@router.get("/report-templates")
async def list_report_templates(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    keyword: Optional[str] = None,
    report_type: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    ReportModel = get_report_template_model()
    if not ReportModel:
        return make_page_response([], 0, page, page_size)

    query = db.query(ReportModel)
    if hasattr(ReportModel, "deleted_at"):
        query = query.filter(ReportModel.deleted_at.is_(None))
    if keyword:
        kw = f"%{keyword}%"
        query = query.filter(or_(ReportModel.name.like(kw), ReportModel.code.like(kw)))
    if report_type:
        query = query.filter(ReportModel.report_type == report_type)
    total = query.count()
    items = query.order_by(desc(ReportModel.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)


@router.post("/report-templates")
async def create_report_template(
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    ReportModel = get_report_template_model()
    if not ReportModel:
        raise HTTPException(status_code=501, detail="报表模板模型未定义")

    template_content = data.get("template_content")
    if isinstance(template_content, (dict, list)):
        template_content = json.dumps(template_content, ensure_ascii=False)

    template = ReportModel(
        id=str(uuid.uuid4()),
        code=data.get("code", f"RPT-{datetime.now().strftime('%Y%m%d%H%M%S')}"),
        name=data.get("name"),
        report_type=data.get("report_type", "general"),
        template_content=template_content,
        output_format=data.get("output_format", "pdf"),
        description=data.get("description"),
        status=data.get("status", "active"),
        created_by=user.id,
    )
    db.add(template)
    db.commit()
    db.refresh(template)
    return make_response(model_to_dict(template))


@router.get("/report-templates/{template_id}")
async def get_report_template(
    template_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    ReportModel = get_report_template_model()
    if not ReportModel:
        raise HTTPException(status_code=404, detail="报表模板不存在")

    template = db.query(ReportModel).filter(ReportModel.id == template_id)
    if hasattr(ReportModel, "deleted_at"):
        template = template.filter(ReportModel.deleted_at.is_(None))
    template = template.first()
    if not template:
        raise HTTPException(status_code=404, detail="报表模板不存在")
    return make_response(model_to_dict(template))


@router.put("/report-templates/{template_id}")
async def update_report_template(
    template_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    ReportModel = get_report_template_model()
    if not ReportModel:
        raise HTTPException(status_code=404, detail="报表模板不存在")

    template = db.query(ReportModel).filter(ReportModel.id == template_id)
    if hasattr(ReportModel, "deleted_at"):
        template = template.filter(ReportModel.deleted_at.is_(None))
    template = template.first()
    if not template:
        raise HTTPException(status_code=404, detail="报表模板不存在")

    for key in ["code", "name", "report_type", "output_format", "description", "status"]:
        if key in data:
            setattr(template, key, data[key])

    if "template_content" in data:
        tc = data["template_content"]
        if isinstance(tc, (dict, list)):
            tc = json.dumps(tc, ensure_ascii=False)
        template.template_content = tc

    template.updated_by = user.id
    template.updated_at = datetime.utcnow()
    db.commit()
    db.refresh(template)
    return make_response(model_to_dict(template))


@router.post("/report-templates/{template_id}/render")
async def render_report(
    template_id: str,
    data: dict,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    ReportModel = get_report_template_model()
    if not ReportModel:
        raise HTTPException(status_code=404, detail="报表模板不存在")

    template = db.query(ReportModel).filter(ReportModel.id == template_id)
    if hasattr(ReportModel, "deleted_at"):
        template = template.filter(ReportModel.deleted_at.is_(None))
    template = template.first()
    if not template:
        raise HTTPException(status_code=404, detail="报表模板不存在")

    parameters = data.get("parameters", {})
    context = {
        "template_id": template.id,
        "template_name": template.name,
        "report_type": template.report_type,
        "parameters": parameters,
        "rendered_at": datetime.utcnow().isoformat(),
        "rendered_by": user.id,
        "data": data.get("data", {}),
    }

    return make_response({
        "template": model_to_dict(template),
        "context": context,
        "message": "报表渲染完成",
    })
