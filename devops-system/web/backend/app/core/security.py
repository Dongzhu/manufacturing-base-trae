from datetime import datetime, timedelta
from typing import Any, Optional, Union
import os
import sys
import bcrypt
from jose import jwt

from app.core.config import settings


def get_password_hash(password: str) -> str:
    return bcrypt.hashpw(password.encode('utf-8'), bcrypt.gensalt()).decode('utf-8')


def verify_password(plain_password: str, hashed_password: str) -> bool:
    try:
        return bcrypt.checkpw(plain_password.encode('utf-8'), hashed_password.encode('utf-8'))
    except Exception:
        return False


def _load_default_users() -> dict:
    """从环境变量加载初始管理员账户，避免源码硬编码弱口令。

    支持两种配置方式：
    1. DEVOPS_ADMIN_PASSWORD_HASH：bcrypt 哈希（推荐，生产环境用）
    2. DEVOPS_ADMIN_PASSWORD：明文密码（仅开发环境便利，会打印警告）

    若两者均未配置：
    - 开发模式（DEVOPS_SERVER__DEBUG=true）或 pytest 测试环境：回退到 admin/admin123 并打印警告
    - 生产模式：返回空 dict，无默认账户可登录（必须通过其他途径初始化）
    """
    username = os.environ.get("DEVOPS_ADMIN_USERNAME", "admin")
    password_hash = os.environ.get("DEVOPS_ADMIN_PASSWORD_HASH")
    plain_password = os.environ.get("DEVOPS_ADMIN_PASSWORD")
    debug_mode = getattr(settings.server, "debug", False)
    # pytest 环境也视为开发模式，确保测试可重现
    in_pytest = os.environ.get("PYTEST_CURRENT_TEST") is not None or "pytest" in sys.modules

    if password_hash:
        hashed = password_hash
    elif plain_password:
        hashed = get_password_hash(plain_password)
        if debug_mode:
            print(
                "[SECURITY WARNING] 使用 DEVOPS_ADMIN_PASSWORD 明文密码，"
                "建议改用 DEVOPS_ADMIN_PASSWORD_HASH 传入 bcrypt 哈希。",
                file=sys.stderr,
            )
    elif debug_mode or in_pytest:
        # 开发/测试模式回退：保留 admin/admin123 便于本地调试，但醒目警告
        hashed = get_password_hash("admin123")
        print(
            "[SECURITY WARNING] 未配置 DEVOPS_ADMIN_PASSWORD_HASH / DEVOPS_ADMIN_PASSWORD，"
            "回退到开发默认口令 admin/admin123。生产环境必须配置环境变量！",
            file=sys.stderr,
        )
    else:
        # 生产模式：无默认账户
        return {}

    return {
        username: {
            "username": username,
            "hashed_password": hashed,
            "full_name": "系统管理员",
            "role": "admin",
            "is_active": True,
        }
    }


DEFAULT_USERS = _load_default_users()


def create_access_token(subject: Union[str, Any], expires_delta: Optional[timedelta] = None) -> str:
    if expires_delta:
        expire = datetime.utcnow() + expires_delta
    else:
        expire = datetime.utcnow() + timedelta(minutes=settings.security.access_token_expire_minutes)
    
    to_encode = {"exp": expire, "sub": str(subject), "type": "access"}
    encoded_jwt = jwt.encode(to_encode, settings.security.secret_key, algorithm=settings.security.algorithm)
    return encoded_jwt


def create_refresh_token(subject: Union[str, Any]) -> str:
    expire = datetime.utcnow() + timedelta(days=settings.security.refresh_token_expire_days)
    to_encode = {"exp": expire, "sub": str(subject), "type": "refresh"}
    encoded_jwt = jwt.encode(to_encode, settings.security.secret_key, algorithm=settings.security.algorithm)
    return encoded_jwt


def authenticate_user(username: str, password: str) -> Optional[dict]:
    user = DEFAULT_USERS.get(username)
    if not user:
        return None
    if not verify_password(password, user["hashed_password"]):
        return None
    if not user.get("is_active", True):
        return None
    return user


def get_user_by_username(username: str) -> Optional[dict]:
    return DEFAULT_USERS.get(username)


def decode_token(token: str) -> Optional[str]:
    try:
        payload = jwt.decode(token, settings.security.secret_key, algorithms=[settings.security.algorithm])
        username: str = payload.get("sub")
        if username is None:
            return None
        return username
    except Exception:
        return None
