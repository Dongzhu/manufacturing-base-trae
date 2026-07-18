from datetime import datetime, timedelta
from typing import Optional, List
from jose import JWTError, jwt
import bcrypt
from fastapi import Depends, HTTPException, status
from fastapi.security import HTTPBearer, HTTPAuthorizationCredentials
from sqlalchemy.orm import Session
from app.core.config import settings
from app.core.database import get_db
from app.models.all_models import User, Role

security = HTTPBearer(auto_error=False)


def verify_password(plain_password: str, hashed_password: str) -> bool:
    try:
        return bcrypt.checkpw(plain_password.encode("utf-8"), hashed_password.encode("utf-8"))
    except Exception:
        return False


def get_password_hash(password: str) -> str:
    if len(password) > 72:
        password = password[:72]
    salt = bcrypt.gensalt(rounds=12)
    hashed = bcrypt.hashpw(password.encode("utf-8"), salt)
    return hashed.decode("utf-8")


def create_access_token(data: dict, expires_delta: Optional[timedelta] = None) -> str:
    to_encode = data.copy()
    expire = datetime.utcnow() + (expires_delta or timedelta(minutes=settings.JWT_ACCESS_EXPIRE_MINUTES))
    to_encode.update({"exp": expire, "token_type": "access"})
    if "sub" in to_encode and "user_id" not in to_encode:
        to_encode["user_id"] = to_encode["sub"]
    return jwt.encode(to_encode, settings.JWT_SECRET, algorithm=settings.JWT_ALGORITHM)


def create_refresh_token(data: dict) -> str:
    to_encode = data.copy()
    expire = datetime.utcnow() + timedelta(minutes=settings.JWT_REFRESH_EXPIRE_MINUTES)
    to_encode.update({"exp": expire, "token_type": "refresh"})
    if "sub" in to_encode and "user_id" not in to_encode:
        to_encode["user_id"] = to_encode["sub"]
    return jwt.encode(to_encode, settings.JWT_SECRET, algorithm=settings.JWT_ALGORITHM)


def decode_token(token: str) -> dict:
    try:
        payload = jwt.decode(token, settings.JWT_SECRET, algorithms=[settings.JWT_ALGORITHM])
        return payload
    except JWTError:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="无效的认证凭证",
            headers={"WWW-Authenticate": "Bearer"},
        )


def get_user_roles(db: Session, user: User) -> List[str]:
    roles = []
    if user.is_superuser:
        roles.append("admin")
    if user.role_id:
        role = db.query(Role).filter(Role.id == user.role_id).first()
        if role:
            roles.append(role.code)
    return roles if roles else ["user"]


def get_user_permissions(db: Session, user: User) -> List[str]:
    if user.is_superuser:
        return [
            "production:read", "production:write", "production:approve",
            "warehouse:read", "warehouse:write", "warehouse:approve",
            "purchase:read", "purchase:write", "purchase:approve",
            "quality:read", "quality:approve",
            "system:admin",
        ]
    permissions = []
    if user.role_id:
        role = db.query(Role).filter(Role.id == user.role_id).first()
        if role and role.permissions:
            if isinstance(role.permissions, list):
                permissions = role.permissions
    return permissions


def user_to_dict(db: Session, user: User) -> dict:
    return {
        "id": user.id,
        "username": user.username,
        "display_name": user.real_name or user.username,
        "email": user.email,
        "roles": get_user_roles(db, user),
        "permissions": get_user_permissions(db, user),
    }


def get_current_user(
    credentials: HTTPAuthorizationCredentials = Depends(security),
    db: Session = Depends(get_db),
) -> User:
    if not credentials:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="未提供认证凭证",
            headers={"WWW-Authenticate": "Bearer"},
        )
    payload = decode_token(credentials.credentials)
    user_id = payload.get("user_id") or payload.get("sub")
    if user_id is None:
        raise HTTPException(status_code=401, detail="无效的认证凭证")
    user = db.query(User).filter(User.id == user_id).first()
    if user is None:
        raise HTTPException(status_code=401, detail="用户不存在")
    if not user.is_active:
        raise HTTPException(status_code=403, detail="用户已被禁用")
    return user
