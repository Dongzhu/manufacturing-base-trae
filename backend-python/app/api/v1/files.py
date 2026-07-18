from fastapi import APIRouter, Depends, Query, HTTPException, UploadFile, File, Form
from fastapi.responses import FileResponse
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, desc
from typing import Optional, List
import uuid
from datetime import datetime
import os

from app.core.database import get_db
from app.main import make_response, make_page_response, get_current_user, model_to_dict
from app.models import all_models as models

router = APIRouter()

UPLOAD_DIR = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(__file__)))), "uploads", "files")
os.makedirs(UPLOAD_DIR, exist_ok=True)


def get_file_model():
    if hasattr(models, "File"):
        return models.File
    if hasattr(models, "FileUpload"):
        return models.FileUpload
    if hasattr(models, "AppFile"):
        return models.AppFile
    return None


@router.post("/files/upload")
async def upload_file(
    file: UploadFile = File(...),
    category: Optional[str] = Form(None),
    related_type: Optional[str] = Form(None),
    related_id: Optional[str] = Form(None),
    remark: Optional[str] = Form(None),
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    file_ext = os.path.splitext(file.filename)[1] if file.filename else ""
    stored_name = f"{uuid.uuid4()}{file_ext}"
    file_path = os.path.join(UPLOAD_DIR, stored_name)

    content = await file.read()
    with open(file_path, "wb") as f:
        f.write(content)
    file_size = len(content)

    FileModel = get_file_model()
    if FileModel:
        file_record = FileModel(
            id=str(uuid.uuid4()),
            original_name=file.filename,
            stored_name=stored_name,
            file_path=f"/uploads/files/{stored_name}",
            file_ext=file_ext,
            file_size=file_size,
            mime_type=file.content_type,
            category=category,
            related_type=related_type,
            related_id=related_id,
            remark=remark,
            created_by=user.id,
        )
        db.add(file_record)
        db.commit()
        db.refresh(file_record)
        return make_response(model_to_dict(file_record))
    else:
        return make_response({
            "id": str(uuid.uuid4()),
            "original_name": file.filename,
            "stored_name": stored_name,
            "file_path": f"/uploads/files/{stored_name}",
            "file_ext": file_ext,
            "file_size": file_size,
            "mime_type": file.content_type,
        })


@router.get("/files/{file_id}")
async def download_file(
    file_id: str,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    FileModel = get_file_model()
    file_record = None
    if FileModel:
        file_record = db.query(FileModel).filter(
            FileModel.id == file_id, FileModel.deleted_at.is_(None) if hasattr(FileModel, "deleted_at") else True
        ).first()

    if file_record:
        stored_name = file_record.stored_name
        original_name = file_record.original_name
        mime_type = file_record.mime_type
    else:
        stored_path = os.path.join(UPLOAD_DIR, file_id)
        if os.path.exists(stored_path):
            return FileResponse(stored_path)
        files_in_dir = [f for f in os.listdir(UPLOAD_DIR) if f.startswith(file_id)]
        if not files_in_dir:
            raise HTTPException(status_code=404, detail="文件不存在")
        stored_name = files_in_dir[0]
        original_name = stored_name
        mime_type = None

    full_path = os.path.join(UPLOAD_DIR, stored_name)
    if not os.path.exists(full_path):
        raise HTTPException(status_code=404, detail="文件不存在")

    return FileResponse(
        path=full_path,
        filename=original_name,
        media_type=mime_type or "application/octet-stream",
    )


@router.get("/files")
async def list_files(
    page: int = Query(1, ge=1),
    page_size: int = Query(20, ge=1, le=100),
    category: Optional[str] = None,
    related_type: Optional[str] = None,
    related_id: Optional[str] = None,
    db: Session = Depends(get_db),
    user: models.User = Depends(get_current_user),
):
    FileModel = get_file_model()
    if not FileModel:
        files = []
        for fname in os.listdir(UPLOAD_DIR):
            fpath = os.path.join(UPLOAD_DIR, fname)
            if os.path.isfile(fpath):
                stat = os.stat(fpath)
                files.append({
                    "id": os.path.splitext(fname)[0],
                    "original_name": fname,
                    "stored_name": fname,
                    "file_path": f"/uploads/files/{fname}",
                    "file_ext": os.path.splitext(fname)[1],
                    "file_size": stat.st_size,
                    "created_at": datetime.fromtimestamp(stat.st_ctime).isoformat(),
                })
        total = len(files)
        start = (page - 1) * page_size
        end = start + page_size
        return make_page_response(files[start:end], total, page, page_size)

    query = db.query(FileModel)
    if hasattr(FileModel, "deleted_at"):
        query = query.filter(FileModel.deleted_at.is_(None))
    if category:
        query = query.filter(FileModel.category == category)
    if related_type:
        query = query.filter(FileModel.related_type == related_type)
    if related_id:
        query = query.filter(FileModel.related_id == related_id)
    total = query.count()
    items = query.order_by(desc(FileModel.created_at)).offset((page - 1) * page_size).limit(page_size).all()
    return make_page_response([model_to_dict(i) for i in items], total, page, page_size)
