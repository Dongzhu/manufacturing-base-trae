import uuid
import time
import traceback
from datetime import datetime, timedelta
from typing import Optional, List, Any
from contextlib import asynccontextmanager

from fastapi import FastAPI, Depends, HTTPException, status, Request, Query, UploadFile, File, Form
from fastapi.middleware.cors import CORSMiddleware
from fastapi.middleware.trustedhost import TrustedHostMiddleware
from fastapi.responses import JSONResponse
from fastapi.security import HTTPBearer, HTTPAuthorizationCredentials
from sqlalchemy.orm import Session
from sqlalchemy import func, or_, and_, desc, asc
from jose import JWTError, jwt

from app.core.config import settings
from app.core.database import engine, SessionLocal, Base, get_db
from app.core.security import (
    verify_password, get_password_hash,
    create_access_token, create_refresh_token, decode_token,
    user_to_dict, get_user_roles
)
from app.models import all_models as models
from app.schemas.common import (
    ResponseBase, PageResult, PageQuery, HealthResponse,
    LoginRequest, LoginResponse, TokenRefreshRequest
)

import logging

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("python-backend")


@asynccontextmanager
async def lifespan(app: FastAPI):
    Base.metadata.create_all(bind=engine)
    db = SessionLocal()
    try:
        init_default_data(db)
    finally:
        db.close()
    logger.info(f"智造系统 Python 后端启动于 http://0.0.0.0:{settings.SERVER_PORT}")
    yield


app = FastAPI(
    title=settings.APP_NAME,
    version=settings.VERSION,
    description="智造系统多语言微服务 - Python后端",
    lifespan=lifespan,
    docs_url="/api/v1/docs",
    openapi_url="/api/v1/openapi.json",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

security = HTTPBearer(auto_error=False)


def make_response(data=None, message="success", code=0):
    return {
        "code": code,
        "message": message,
        "data": data,
        "trace_id": str(uuid.uuid4()),
        "timestamp": datetime.utcnow().isoformat() + "Z",
    }


def make_page_response(items, total, page, page_size):
    return make_response({
        "items": items,
        "total": total,
        "page": page,
        "page_size": page_size,
        "total_pages": (total + page_size - 1) // page_size if page_size > 0 else 0,
    })


def get_current_user(
    credentials: HTTPAuthorizationCredentials = Depends(security),
    db: Session = Depends(get_db),
):
    if not credentials:
        raise HTTPException(status_code=401, detail="未提供认证凭证", headers={"WWW-Authenticate": "Bearer"})
    payload = decode_token(credentials.credentials)
    user_id = payload.get("sub")
    if not user_id:
        raise HTTPException(status_code=401, detail="无效的认证凭证")
    user = db.query(models.User).filter(models.User.id == user_id).first()
    if not user:
        raise HTTPException(status_code=401, detail="用户不存在")
    if not user.is_active:
        raise HTTPException(status_code=403, detail="用户已被禁用")
    return user


def require_admin(user: models.User = Depends(get_current_user)):
    if not user.is_superuser:
        raise HTTPException(status_code=403, detail="需要管理员权限")
    return user


def model_to_dict(obj, visited=None):
    if visited is None:
        visited = set()
    if obj is None:
        return None
    if isinstance(obj, (str, int, float, bool)):
        return obj
    if isinstance(obj, datetime):
        return obj.isoformat() + "Z"
    if isinstance(obj, list):
        return [model_to_dict(i, visited.copy()) for i in obj]
    if isinstance(obj, dict):
        return {k: model_to_dict(v, visited.copy()) for k, v in obj.items()}
    if hasattr(obj, '__tablename__'):
        if id(obj) in visited:
            return None
        visited.add(id(obj))
        result = {}
        for c in obj.__table__.columns:
            val = getattr(obj, c.name)
            result[c.name] = model_to_dict(val, visited.copy())
        return result
    return str(obj)


def init_default_data(db: Session):
    admin = db.query(models.User).filter(models.User.username == settings.DEFAULT_ADMIN_USERNAME).first()
    if not admin:
        admin = models.User(
            id=str(uuid.uuid4()),
            username=settings.DEFAULT_ADMIN_USERNAME,
            email="admin@manufacturing.local",
            hashed_password=get_password_hash(settings.DEFAULT_ADMIN_PASSWORD),
            real_name="系统管理员",
            is_active=True,
            is_superuser=True,
            role_id=None,
        )
        db.add(admin)
        db.commit()
        logger.info("默认管理员账号已创建: admin / admin123")

    org_count = db.query(func.count(models.Organization.id)).scalar()
    if org_count == 0:
        org = models.Organization(id=str(uuid.uuid4()), name="智造科技有限公司", code="MANUFACTURING", is_active=True)
        db.add(org)
        db.commit()

    if db.query(func.count(models.Customer.id)).scalar() == 0:
        seed_customers = [
            ("国家电网有限公司", "SGCC", "power", "国家电网"),
            ("中国南方电网有限责任公司", "CSG", "power", "南方电网"),
            ("中国华电集团有限公司", "CHD", "power", "中国华电"),
            ("首都机场集团有限公司", "BCIA", "transportation", "首都机场"),
            ("中国国家铁路集团有限公司", "CHINA-RAILWAY", "transportation", "中铁"),
        ]
        for name, code, industry, contact in seed_customers:
            db.add(models.Customer(
                id=str(uuid.uuid4()), name=name, code=code,
                customer_type="enterprise", industry=industry,
                contact_person=contact, status="active"
            ))
        db.commit()

    if db.query(func.count(models.Supplier.id)).scalar() == 0:
        seed_suppliers = [
            ("华为技术有限公司", "HUAWEI", "electronics"),
            ("海康威视数字技术股份有限公司", "HIKVISION", "electronics"),
            ("浙江大华技术股份有限公司", "DAHUA", "electronics"),
            ("中兴通讯股份有限公司", "ZTE", "electronics"),
        ]
        for name, code, stype in seed_suppliers:
            db.add(models.Supplier(
                id=str(uuid.uuid4()), name=name, code=code,
                supplier_type=stype, status="active"
            ))
        db.commit()

    if db.query(func.count(models.Material.id)).scalar() == 0:
        seed_materials = [
            ("高清网络摄像机", "MAT-CAM-001", "electronic", "200万像素", "台", 450.0),
            ("球型摄像机", "MAT-CAM-002", "electronic", "400万像素30倍变焦", "台", 2800.0),
            ("网络硬盘录像机", "MAT-NVR-001", "electronic", "32路8盘位", "台", 3200.0),
            ("监控硬盘", "MAT-HDD-001", "component", "4TB 监控级", "块", 680.0),
            ("网络交换机", "MAT-SW-001", "network", "24口千兆PoE", "台", 1850.0),
            ("光纤收发器", "MAT-FIBER-001", "network", "千兆单模单纤", "对", 180.0),
            ("电源线", "MAT-CABLE-001", "cable", "RVV2*1.0", "米", 3.5),
            ("网线", "MAT-CABLE-002", "cable", "CAT6 六类非屏蔽", "米", 2.8),
        ]
        for name, code, mtype, spec, unit, price in seed_materials:
            db.add(models.Material(
                id=str(uuid.uuid4()), name=name, code=code,
                material_type=mtype, specification=spec,
                unit=unit, unit_price=price, status="active"
            ))
        db.commit()

    if db.query(func.count(models.Product.id)).scalar() == 0:
        db.add(models.Product(
            id=str(uuid.uuid4()), name="电力视频监控系统", code="PRD-PVSS-001",
            product_type="system", specification="200路接入", model="PVSS-Pro-V3",
            unit="套", unit_price=580000.0, status="active"
        ))
        db.add(models.Product(
            id=str(uuid.uuid4()), name="智能变电站辅助系统", code="PRD-ISAS-001",
            product_type="system", specification="110kV变电站", model="ISAS-V2",
            unit="套", unit_price=320000.0, status="active"
        ))
        db.commit()

    if db.query(func.count(models.Warehouse.id)).scalar() == 0:
        db.add(models.Warehouse(id=str(uuid.uuid4()), name="主仓库", code="WH-MAIN", warehouse_type="general", status="active"))
        db.add(models.Warehouse(id=str(uuid.uuid4()), name="电子物料仓", code="WH-ELEC", warehouse_type="electronic", status="active"))
        db.commit()

    if db.query(func.count(models.Project.id)).scalar() == 0:
        customers = db.query(models.Customer).all()
        products = db.query(models.Product).all()
        for i in range(5):
            if i < len(customers) and i < len(products):
                proj = models.Project(
                    id=str(uuid.uuid4()),
                    name=f"{customers[i].name}视频监控项目",
                    code=f"PRJ-{2024001 + i}",
                    project_type="power_surveillance",
                    customer_id=customers[i].id,
                    status="active",
                    priority="high",
                    budget=2000000 + i * 500000,
                    description=f"{customers[i].name}视频监控系统建设项目",
                    location="北京市",
                )
                db.add(proj)
        db.commit()

    settings_count = db.query(func.count(models.SystemSetting.id)).scalar()
    if settings_count == 0:
        defaults = [
            ("system.name", "智造系统", "string", "general"),
            ("system.version", settings.VERSION, "string", "general"),
            ("system.language", "zh-CN", "string", "general"),
        ]
        for key, value, vtype, category in defaults:
            db.add(models.SystemSetting(
                id=str(uuid.uuid4()), setting_key=key, setting_value=value,
                value_type=vtype, category=category
            ))
        db.commit()


def apply_pagination(query, db, model, page_query: PageQuery):
    if page_query.keyword:
        kw = f"%{page_query.keyword}%"
        if hasattr(model, 'name'):
            query = query.filter(or_(model.name.like(kw), model.code.like(kw) if hasattr(model, 'code') else False))
    if page_query.status and hasattr(model, 'status'):
        query = query.filter(model.status == page_query.status)

    total = query.count()
    offset = (page_query.page - 1) * page_query.page_size
    items = query.offset(offset).limit(page_query.page_size).all()
    return items, total


@app.middleware("http")
async def log_requests(request: Request, call_next):
    start = time.time()
    response = await call_next(request)
    duration = time.time() - start
    logger.info(f"{request.method} {request.url.path} -> {response.status_code} ({duration*1000:.1f}ms)")
    return response


@app.exception_handler(Exception)
async def global_exception_handler(request: Request, exc: Exception):
    logger.error(f"Unhandled exception: {exc}\n{traceback.format_exc()}")
    return JSONResponse(
        status_code=500,
        content=make_response(message=f"服务器内部错误: {str(exc)}", code=500),
    )


@app.get("/api/v1/health")
async def health():
    try:
        from sqlalchemy import text
        db = SessionLocal()
        db.execute(text("SELECT 1"))
        db.close()
        return make_response(HealthResponse(status="ok", database="connected", cache="connected", version=settings.VERSION).model_dump())
    except Exception as e:
        return make_response(HealthResponse(status="degraded", database="disconnected", cache="connected", version=settings.VERSION).model_dump(), message=str(e), code=503)


@app.post("/api/v1/auth/login")
async def login(req: LoginRequest, db: Session = Depends(get_db)):
    user = db.query(models.User).filter(models.User.username == req.username).first()
    if not user or not verify_password(req.password, user.hashed_password):
        raise HTTPException(status_code=401, detail="用户名或密码错误")
    user.last_login_at = datetime.utcnow()
    db.commit()

    roles = get_user_roles(db, user)
    token_data = {"sub": user.id, "user_id": user.id, "username": user.username, "roles": roles}
    access_token = create_access_token(token_data)
    refresh_token = create_refresh_token(token_data)

    return make_response({
        "access_token": access_token,
        "refresh_token": refresh_token,
        "expires_in": settings.JWT_ACCESS_EXPIRE_MINUTES * 60,
        "token_type": "bearer",
        "user": user_to_dict(db, user),
    })


@app.post("/api/v1/auth/refresh")
async def refresh_token(req: TokenRefreshRequest, db: Session = Depends(get_db)):
    payload = decode_token(req.refresh_token)
    user_id = payload.get("user_id") or payload.get("sub")
    user = db.query(models.User).filter(models.User.id == user_id).first()
    if not user:
        raise HTTPException(status_code=401, detail="无效的刷新令牌")
    roles = get_user_roles(db, user)
    token_data = {"sub": user.id, "user_id": user.id, "username": user.username, "roles": roles}
    access_token = create_access_token(token_data)
    return make_response({"access_token": access_token, "token_type": "bearer", "expires_in": settings.JWT_ACCESS_EXPIRE_MINUTES * 60})


@app.get("/api/v1/auth/me")
async def get_me(
    credentials: HTTPAuthorizationCredentials = Depends(security),
    db: Session = Depends(get_db),
):
    if not credentials:
        raise HTTPException(status_code=401, detail="未提供认证凭证")
    payload = decode_token(credentials.credentials)
    user_id = payload.get("user_id") or payload.get("sub")
    if not user_id:
        raise HTTPException(status_code=401, detail="无效的认证凭证")
    user = db.query(models.User).filter(models.User.id == user_id).first()
    if not user:
        raise HTTPException(status_code=401, detail="用户不存在")
    if not user.is_active:
        raise HTTPException(status_code=403, detail="用户已被禁用")
    return make_response(user_to_dict(db, user))


@app.post("/api/v1/auth/logout")
async def logout(user: models.User = Depends(get_current_user)):
    return make_response(message="退出成功")


@app.get("/api/v1/dashboard/stats")
async def dashboard_stats(db: Session = Depends(get_db), user: models.User = Depends(get_current_user)):
    stats = {
        "projects": db.query(func.count(models.Project.id)).filter(models.Project.deleted_at.is_(None)).scalar() or 0,
        "customers": db.query(func.count(models.Customer.id)).filter(models.Customer.deleted_at.is_(None)).scalar() or 0,
        "suppliers": db.query(func.count(models.Supplier.id)).filter(models.Supplier.deleted_at.is_(None)).scalar() or 0,
        "materials": db.query(func.count(models.Material.id)).filter(models.Material.deleted_at.is_(None)).scalar() or 0,
        "purchase_orders": db.query(func.count(models.PurchaseOrder.id)).filter(models.PurchaseOrder.deleted_at.is_(None)).scalar() or 0,
        "production_orders": db.query(func.count(models.ProductionOrder.id)).filter(models.ProductionOrder.deleted_at.is_(None)).scalar() or 0,
        "boms": db.query(func.count(models.BOM.id)).filter(models.BOM.deleted_at.is_(None)).scalar() or 0,
        "contracts": db.query(func.count(models.Contract.id)).filter(models.Contract.deleted_at.is_(None)).scalar() or 0,
        "model_assets": db.query(func.count(models.ModelAsset.id)).filter(models.ModelAsset.deleted_at.is_(None)).scalar() or 0,
    }
    return make_response(stats)


def register_crud_routes():
    pass


from app.api.v1 import projects, boms, materials, customers, suppliers, purchase, production, inventory, contracts, models_assets, users, audit_logs, settings as settings_api, files, reports

app.include_router(projects.router, prefix="/api/v1", tags=["项目管理"])
app.include_router(boms.router, prefix="/api/v1", tags=["BOM管理"])
app.include_router(materials.router, prefix="/api/v1", tags=["物料管理"])
app.include_router(customers.router, prefix="/api/v1", tags=["客户管理"])
app.include_router(suppliers.router, prefix="/api/v1", tags=["供应商管理"])
app.include_router(purchase.router, prefix="/api/v1", tags=["采购管理"])
app.include_router(production.router, prefix="/api/v1", tags=["生产管理"])
app.include_router(inventory.router, prefix="/api/v1", tags=["库存管理"])
app.include_router(contracts.router, prefix="/api/v1", tags=["合同管理"])
app.include_router(models_assets.router, prefix="/api/v1", tags=["模型资产管理"])
app.include_router(users.router, prefix="/api/v1", tags=["用户管理"])
app.include_router(audit_logs.router, prefix="/api/v1", tags=["审计日志"])
app.include_router(settings_api.router, prefix="/api/v1", tags=["系统设置"])
app.include_router(files.router, prefix="/api/v1", tags=["文件管理"])
app.include_router(reports.router, prefix="/api/v1", tags=["报表管理"])


@app.on_event("startup")
async def startup_event():
    pass
