import pytest
from unittest.mock import patch, MagicMock
from fastapi import HTTPException

from app.api.deps import (
    get_current_user,
    get_current_active_superuser,
    get_services,
    services,
)
from app.core.security import create_access_token, create_refresh_token


class TestGetCurrentUser:
    @pytest.mark.asyncio
    async def test_get_current_user_valid_token(self):
        token = create_access_token("admin")
        user = await get_current_user(token)
        assert user is not None
        assert user["username"] == "admin"

    @pytest.mark.asyncio
    async def test_get_current_user_no_token(self):
        with pytest.raises(HTTPException) as exc_info:
            await get_current_user(None)
        assert exc_info.value.status_code == 401
        assert exc_info.value.detail == "未提供认证凭证"

    @pytest.mark.asyncio
    async def test_get_current_user_invalid_token(self):
        with pytest.raises(HTTPException) as exc_info:
            await get_current_user("invalid.token.string")
        assert exc_info.value.status_code == 401
        assert exc_info.value.detail == "无效的认证凭证或已过期"

    @pytest.mark.asyncio
    async def test_get_current_user_nonexistent_user(self):
        token = create_access_token("nonexistent_user")
        with pytest.raises(HTTPException) as exc_info:
            await get_current_user(token)
        assert exc_info.value.status_code == 401
        assert exc_info.value.detail == "用户不存在"


class TestGetCurrentActiveSuperuser:
    @pytest.mark.asyncio
    async def test_get_current_active_superuser_admin(self):
        admin_user = {
            "username": "admin",
            "role": "admin",
            "is_active": True
        }
        user = await get_current_active_superuser(admin_user)
        assert user == admin_user

    @pytest.mark.asyncio
    async def test_get_current_active_superuser_non_admin(self):
        regular_user = {
            "username": "user",
            "role": "user",
            "is_active": True
        }
        with pytest.raises(HTTPException) as exc_info:
            await get_current_active_superuser(regular_user)
        assert exc_info.value.status_code == 403
        assert exc_info.value.detail == "权限不足，需要管理员权限"

    @pytest.mark.asyncio
    async def test_get_current_active_superuser_inactive_user(self):
        inactive_user = {
            "username": "admin",
            "role": "admin",
            "is_active": False
        }
        user = await get_current_active_superuser(inactive_user)
        assert user == inactive_user


class TestServices:
    def test_get_services_returns_container(self):
        container = get_services()
        assert container is not None
        assert hasattr(container, 'docker')
        assert hasattr(container, 'monitor')
        assert hasattr(container, 'deploy')
        assert hasattr(container, 'logs')
        assert hasattr(container, 'projects')

    def test_services_singleton(self):
        container1 = get_services()
        container2 = get_services()
        assert container1 is container2