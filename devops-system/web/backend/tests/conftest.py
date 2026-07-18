import pytest
from fastapi.testclient import TestClient
from unittest.mock import MagicMock, patch
from pathlib import Path
import tempfile
import shutil

from app.main import app
from app.api.deps import get_services, ServiceContainer
from app.core.config import settings


@pytest.fixture(scope="session")
def test_client():
    return TestClient(app)


@pytest.fixture(scope="function")
def temp_data_dir():
    with tempfile.TemporaryDirectory() as tmpdir:
        yield Path(tmpdir)


@pytest.fixture(scope="function")
def mock_services(temp_data_dir):
    with patch("app.api.deps.get_services") as mock_get_services:
        mock_container = MagicMock(spec=ServiceContainer)
        mock_container.docker.is_available.return_value = False
        mock_get_services.return_value = mock_container
        yield mock_container


@pytest.fixture(scope="function")
def valid_user_credentials():
    return {
        "username": "admin",
        "password": "admin123"
    }


@pytest.fixture(scope="function")
def login_user(test_client, valid_user_credentials):
    response = test_client.post(
        "/api/auth/login",
        data={
            "username": valid_user_credentials["username"],
            "password": valid_user_credentials["password"]
        }
    )
    assert response.status_code == 200
    return response.json()


@pytest.fixture(scope="function")
def auth_headers(login_user):
    return {
        "Authorization": f"Bearer {login_user['access_token']}"
    }