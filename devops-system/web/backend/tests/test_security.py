import pytest
from datetime import timedelta

from app.core.security import (
    get_password_hash,
    verify_password,
    create_access_token,
    create_refresh_token,
    authenticate_user,
    get_user_by_username,
    decode_token,
    DEFAULT_USERS,
)


class TestPasswordHashing:
    def test_get_password_hash_produces_valid_hash(self):
        password = "test_password_123"
        hashed = get_password_hash(password)
        assert hashed is not None
        assert len(hashed) > 0
        assert hashed != password

    def test_verify_password_correct_password(self):
        password = "test_password_123"
        hashed = get_password_hash(password)
        assert verify_password(password, hashed) is True

    def test_verify_password_incorrect_password(self):
        password = "test_password_123"
        hashed = get_password_hash(password)
        assert verify_password("wrong_password", hashed) is False

    def test_verify_password_invalid_hash_format(self):
        assert verify_password("password", "invalid_hash_format") is False


class TestJWTTokenGeneration:
    def test_create_access_token_produces_token(self):
        token = create_access_token("test_user")
        assert token is not None
        assert isinstance(token, str)
        assert len(token) > 0

    def test_create_access_token_with_custom_expiry(self):
        expiry = timedelta(hours=24)
        token = create_access_token("test_user", expires_delta=expiry)
        assert token is not None
        decoded = decode_token(token)
        assert decoded == "test_user"

    def test_create_refresh_token_produces_token(self):
        token = create_refresh_token("test_user")
        assert token is not None
        assert isinstance(token, str)
        assert len(token) > 0

    def test_decode_token_valid_token(self):
        token = create_access_token("test_user")
        decoded = decode_token(token)
        assert decoded == "test_user"

    def test_decode_token_invalid_token(self):
        decoded = decode_token("invalid.token.string")
        assert decoded is None

    def test_decode_token_expired_token(self):
        short_expiry = timedelta(seconds=-1)
        token = create_access_token("test_user", expires_delta=short_expiry)
        decoded = decode_token(token)
        assert decoded is None


class TestUserAuthentication:
    def test_authenticate_user_valid_credentials(self):
        user = authenticate_user("admin", "admin123")
        assert user is not None
        assert user["username"] == "admin"
        assert user["role"] == "admin"
        assert user["is_active"] is True

    def test_authenticate_user_invalid_username(self):
        user = authenticate_user("nonexistent", "password")
        assert user is None

    def test_authenticate_user_invalid_password(self):
        user = authenticate_user("admin", "wrong_password")
        assert user is None

    def test_get_user_by_username_existing_user(self):
        user = get_user_by_username("admin")
        assert user is not None
        assert user["username"] == "admin"

    def test_get_user_by_username_nonexistent_user(self):
        user = get_user_by_username("nonexistent")
        assert user is None