from pydantic_settings import BaseSettings
from typing import Optional


class Settings(BaseSettings):
    APP_NAME: str = "智造系统 Python 后端"
    VERSION: str = "0.7.2-python"
    SERVER_PORT: int = 8081
    DEBUG: bool = True

    DATABASE_URL: str = "sqlite:///./manufacturing_python.db"

    JWT_SECRET: str = "manufacturing-jwt-secret-key-2024-python-backend-32chars"
    JWT_ALGORITHM: str = "HS256"
    JWT_ACCESS_EXPIRE_MINUTES: int = 1440
    JWT_REFRESH_EXPIRE_MINUTES: int = 10080

    STORAGE_PATH: str = "./storage"
    RATE_LIMIT_MAX: int = 300
    RATE_LIMIT_WINDOW: int = 60

    CORS_ORIGINS: list[str] = ["*"]

    DEFAULT_ADMIN_USERNAME: str = "admin"
    DEFAULT_ADMIN_PASSWORD: str = "admin123"

    class Config:
        env_file = ".env"
        case_sensitive = True


settings = Settings()
