import os
from functools import lru_cache
from pathlib import Path
from typing import List, Optional
from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


BASE_DIR = Path(__file__).resolve().parent.parent.parent.parent
CONFIG_FILE = BASE_DIR / "config" / "config.yaml"


class MonitoringSettings(BaseSettings):
    interval: int = Field(default=30, ge=1, description="监控刷新间隔（秒）")
    cpu_threshold: float = Field(default=80.0, ge=0, le=100, description="CPU告警阈值（%）")
    memory_threshold: float = Field(default=85.0, ge=0, le=100, description="内存告警阈值（%）")
    disk_threshold: float = Field(default=90.0, ge=0, le=100, description="磁盘告警阈值（%）")
    alert_webhook: Optional[str] = Field(default=None, description="告警Webhook URL")


class ServerSettings(BaseSettings):
    host: str = Field(default="0.0.0.0", description="服务器监听地址")
    port: int = Field(default=9000, ge=1, le=65535, description="服务器监听端口")
    workers: int = Field(default=1, ge=1, description="工作进程数")
    debug: bool = Field(default=False, description="调试模式")
    reload: bool = Field(default=False, description="自动重载")


class SecuritySettings(BaseSettings):
    # 安全：默认 None，启动时强制校验。未设置 DEVOPS_SECURITY__SECRET_KEY 时拒绝启动，
    # 防止攻击者用公开的弱密钥签名任意 JWT 绕过鉴权。
    # 开发模式（DEVOPS_SERVER__DEBUG=true）下自动生成一次性随机密钥并打印警告。
    secret_key: Optional[str] = Field(default=None, description="JWT密钥（必须通过环境变量配置）")
    algorithm: str = Field(default="HS256", description="JWT算法")
    access_token_expire_minutes: int = Field(default=1440, ge=1, description="访问令牌过期时间（分钟）")
    refresh_token_expire_days: int = Field(default=7, ge=1, description="刷新令牌过期时间（天）")
    bcrypt_rounds: int = Field(default=12, ge=4, le=30, description="bcrypt加密轮数")
    cors_origins: List[str] = Field(default_factory=lambda: ["*"], description="CORS允许的源")
    cors_allow_credentials: bool = Field(default=True, description="允许凭证")


class LogSettings(BaseSettings):
    level: str = Field(default="INFO", description="日志级别")
    format: str = Field(
        default="%(asctime)s - %(name)s - %(levelname)s - %(message)s",
        description="日志格式"
    )
    file: Optional[str] = Field(default=None, description="日志文件路径")
    max_bytes: int = Field(default=10 * 1024 * 1024, description="日志文件最大大小（字节）")
    backup_count: int = Field(default=5, ge=0, description="日志文件备份数量")


class DockerSettings(BaseSettings):
    base_url: Optional[str] = Field(default=None, description="Docker daemon地址")
    timeout: int = Field(default=10, ge=1, description="Docker API超时时间（秒）")


class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_prefix="DEVOPS_",
        env_nested_delimiter="__",
        case_sensitive=False,
        extra="ignore"
    )

    app_name: str = Field(default="DevOps智能运维平台", description="应用名称")
    app_version: str = Field(default="1.0.0", description="应用版本")
    app_description: str = Field(default="智能制造系统自动化运维、部署、监控平台", description="应用描述")
    api_prefix: str = Field(default="/api", description="API前缀")
    project_root: str = Field(default=str(BASE_DIR.parent), description="项目根目录")

    server: ServerSettings = Field(default_factory=ServerSettings)
    security: SecuritySettings = Field(default_factory=SecuritySettings)
    logging: LogSettings = Field(default_factory=LogSettings)
    monitoring: MonitoringSettings = Field(default_factory=MonitoringSettings)
    docker: DockerSettings = Field(default_factory=DockerSettings)


@lru_cache()
def get_settings() -> Settings:
    s = Settings()
    # 安全：强制校验 JWT secret_key，防止使用空值或公开弱密钥。
    # 开发模式或测试环境下自动生成一次性随机密钥（重启后所有 token 失效），生产模式拒绝启动。
    import sys as _sys
    in_pytest = "pytest" in _sys.modules or os.environ.get("PYTEST_CURRENT_TEST") is not None
    if not s.security.secret_key:
        if s.server.debug or in_pytest:
            import secrets as _secrets
            s.security.secret_key = _secrets.token_urlsafe(48)
            print(
                "[SECURITY WARNING] DEVOPS_SECURITY__SECRET_KEY 未配置，已为开发/测试模式生成一次性随机密钥。\n"
                "重启后所有已签发 token 将失效。生产环境必须通过环境变量显式配置。",
                file=_sys.stderr,
            )
        else:
            raise RuntimeError(
                "安全启动失败：DEVOPS_SECURITY__SECRET_KEY 未配置。"
                "请通过环境变量设置至少 32 字符的随机密钥，"
                "或在开发模式下设置 DEVOPS_SERVER__DEBUG=true。"
            )
    elif len(s.security.secret_key) < 32:
        raise RuntimeError(
            "安全启动失败：DEVOPS_SECURITY__SECRET_KEY 长度不足 32 字符，"
            f"当前长度 {len(s.security.secret_key)}。请使用更长的随机密钥。"
        )
    return s


settings = get_settings()
