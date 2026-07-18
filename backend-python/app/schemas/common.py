from pydantic import BaseModel, ConfigDict
from typing import Optional, Any, Generic, TypeVar, List
from datetime import datetime

T = TypeVar("T")


class ResponseBase(BaseModel, Generic[T]):
    code: int = 0
    message: str = "success"
    data: Optional[T] = None
    trace_id: Optional[str] = None
    timestamp: str = ""

    model_config = ConfigDict(from_attributes=True)


class PageResult(BaseModel, Generic[T]):
    items: List[T] = []
    total: int = 0
    page: int = 1
    page_size: int = 20
    total_pages: int = 0


class PageQuery(BaseModel):
    page: int = 1
    page_size: int = 20
    keyword: Optional[str] = None
    status: Optional[str] = None
    sort_by: Optional[str] = "created_at"
    sort_order: Optional[str] = "desc"


class HealthResponse(BaseModel):
    status: str = "ok"
    database: str = "connected"
    cache: str = "connected"
    version: str = ""


class LoginRequest(BaseModel):
    username: str
    password: str


class LoginResponse(BaseModel):
    access_token: str
    refresh_token: str
    token_type: str = "bearer"
    expires_in: int = 86400
    user: dict


class TokenRefreshRequest(BaseModel):
    refresh_token: str
