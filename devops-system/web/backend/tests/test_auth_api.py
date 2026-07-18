import pytest


class TestAuthLogin:
    def test_login_success(self, test_client, valid_user_credentials):
        response = test_client.post(
            "/api/auth/login",
            data={
                "username": valid_user_credentials["username"],
                "password": valid_user_credentials["password"]
            }
        )
        assert response.status_code == 200
        data = response.json()
        assert "access_token" in data
        assert "refresh_token" in data
        assert data["token_type"] == "bearer"
        assert data["user"]["username"] == "admin"
        assert data["user"]["role"] == "admin"

    def test_login_invalid_username(self, test_client):
        response = test_client.post(
            "/api/auth/login",
            data={"username": "nonexistent", "password": "password"}
        )
        assert response.status_code == 401
        assert response.json()["detail"] == "用户名或密码错误"

    def test_login_invalid_password(self, test_client):
        response = test_client.post(
            "/api/auth/login",
            data={"username": "admin", "password": "wrong_password"}
        )
        assert response.status_code == 401
        assert response.json()["detail"] == "用户名或密码错误"

    def test_login_missing_credentials(self, test_client):
        response = test_client.post(
            "/api/auth/login",
            data={}
        )
        assert response.status_code == 422


class TestAuthRefresh:
    def test_refresh_token_success(self, test_client, login_user):
        refresh_token = login_user["refresh_token"]
        response = test_client.post(
            "/api/auth/refresh",
            params={"refresh_token": refresh_token}
        )
        assert response.status_code == 200
        data = response.json()
        assert "access_token" in data
        assert "refresh_token" in data
        assert data["token_type"] == "bearer"

    def test_refresh_token_invalid(self, test_client):
        response = test_client.post(
            "/api/auth/refresh",
            params={"refresh_token": "invalid.token.string"}
        )
        assert response.status_code == 401
        assert response.json()["detail"] == "无效的刷新令牌"

    def test_refresh_token_missing(self, test_client):
        response = test_client.post("/api/auth/refresh")
        assert response.status_code == 422


class TestAuthMe:
    def test_get_me_success(self, test_client, auth_headers):
        response = test_client.get(
            "/api/auth/me",
            headers=auth_headers
        )
        assert response.status_code == 200
        data = response.json()
        assert data["username"] == "admin"
        assert data["role"] == "admin"

    def test_get_me_no_token(self, test_client):
        response = test_client.get("/api/auth/me")
        assert response.status_code == 401
        assert response.json()["detail"] == "未提供认证凭证"

    def test_get_me_invalid_token(self, test_client):
        response = test_client.get(
            "/api/auth/me",
            headers={"Authorization": "Bearer invalid.token"}
        )
        assert response.status_code == 401
        assert response.json()["detail"] == "无效的认证凭证或已过期"