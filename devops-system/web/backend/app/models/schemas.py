from datetime import datetime
from enum import Enum
from typing import Any, Dict, List, Optional
from pydantic import BaseModel, Field, EmailStr


class ServiceStatus(str, Enum):
    RUNNING = "running"
    STOPPED = "stopped"
    ERROR = "error"
    RESTARTING = "restarting"
    STARTING = "starting"
    UNKNOWN = "unknown"


class AlertLevel(str, Enum):
    INFO = "info"
    WARNING = "warning"
    ERROR = "error"
    CRITICAL = "critical"


class ServiceInfo(BaseModel):
    id: str = Field(..., description="服务ID")
    name: str = Field(..., description="服务名称")
    status: ServiceStatus = Field(default=ServiceStatus.UNKNOWN, description="服务状态")
    image: Optional[str] = Field(default=None, description="Docker镜像")
    created_at: Optional[datetime] = Field(default=None, description="创建时间")
    started_at: Optional[datetime] = Field(default=None, description="启动时间")
    ports: List[str] = Field(default_factory=list, description="端口映射")
    cpu_usage: float = Field(default=0.0, description="CPU使用率(%)")
    memory_usage: int = Field(default=0, description="内存使用量(bytes)")
    memory_limit: int = Field(default=0, description="内存限制(bytes)")
    network_rx: int = Field(default=0, description="网络接收(bytes)")
    network_tx: int = Field(default=0, description="网络发送(bytes)")
    labels: Dict[str, str] = Field(default_factory=dict, description="容器标签")


class CpuMetrics(BaseModel):
    percent: float = Field(default=0.0, description="CPU使用率(%)")
    count: int = Field(default=0, description="CPU核心数")
    per_cpu: List[float] = Field(default_factory=list, description="每个核心使用率")
    load_avg_1m: float = Field(default=0.0, description="1分钟负载")
    load_avg_5m: float = Field(default=0.0, description="5分钟负载")
    load_avg_15m: float = Field(default=0.0, description="15分钟负载")


class MemoryMetrics(BaseModel):
    total: int = Field(default=0, description="总内存(bytes)")
    available: int = Field(default=0, description="可用内存(bytes)")
    used: int = Field(default=0, description="已用内存(bytes)")
    percent: float = Field(default=0.0, description="内存使用率(%)")
    swap_total: int = Field(default=0, description="交换区总量(bytes)")
    swap_used: int = Field(default=0, description="交换区已用(bytes)")
    swap_percent: float = Field(default=0.0, description="交换区使用率(%)")


class DiskMetrics(BaseModel):
    total: int = Field(default=0, description="总磁盘空间(bytes)")
    used: int = Field(default=0, description="已用空间(bytes)")
    free: int = Field(default=0, description="可用空间(bytes)")
    percent: float = Field(default=0.0, description="磁盘使用率(%)")
    read_bytes: int = Field(default=0, description="磁盘读取(bytes)")
    write_bytes: int = Field(default=0, description="磁盘写入(bytes)")


class NetworkMetrics(BaseModel):
    bytes_sent: int = Field(default=0, description="发送字节数")
    bytes_recv: int = Field(default=0, description="接收字节数")
    packets_sent: int = Field(default=0, description="发送数据包数")
    packets_recv: int = Field(default=0, description="接收数据包数")
    errors_in: int = Field(default=0, description="接收错误数")
    errors_out: int = Field(default=0, description="发送错误数")
    drops_in: int = Field(default=0, description="接收丢包数")
    drops_out: int = Field(default=0, description="发送丢包数")


class SystemMetrics(BaseModel):
    timestamp: datetime = Field(default_factory=datetime.now, description="采集时间")
    cpu: CpuMetrics = Field(default_factory=CpuMetrics, description="CPU指标")
    memory: MemoryMetrics = Field(default_factory=MemoryMetrics, description="内存指标")
    disk: DiskMetrics = Field(default_factory=DiskMetrics, description="磁盘指标")
    network: NetworkMetrics = Field(default_factory=NetworkMetrics, description="网络指标")
    uptime: float = Field(default=0.0, description="系统运行时间(秒)")


class DeployRequest(BaseModel):
    project_id: str = Field(..., description="项目ID")
    service_name: str = Field(..., description="服务名称")
    branch: str = Field(default="main", description="Git分支")
    commit: Optional[str] = Field(default=None, description="指定Commit")
    build_args: Dict[str, str] = Field(default_factory=dict, description="构建参数")
    env_vars: Dict[str, str] = Field(default_factory=dict, description="环境变量")
    backup: bool = Field(default=True, description="是否备份")
    force: bool = Field(default=False, description="强制部署")


class DeployResponse(BaseModel):
    deploy_id: str = Field(..., description="部署ID")
    project_id: str = Field(..., description="项目ID")
    service_name: str = Field(..., description="服务名称")
    status: str = Field(default="pending", description="部署状态")
    message: str = Field(default="", description="消息")
    started_at: datetime = Field(default_factory=datetime.now, description="开始时间")
    finished_at: Optional[datetime] = Field(default=None, description="结束时间")
    duration: float = Field(default=0.0, description="耗时(秒)")
    log: List[str] = Field(default_factory=list, description="部署日志")


class BackupInfo(BaseModel):
    backup_id: str = Field(..., description="备份ID")
    project_id: str = Field(..., description="项目ID")
    service_name: str = Field(..., description="服务名称")
    backup_type: str = Field(default="full", description="备份类型")
    backup_path: str = Field(..., description="备份路径")
    size: int = Field(default=0, description="备份大小(bytes)")
    created_at: datetime = Field(default_factory=datetime.now, description="创建时间")
    created_by: Optional[str] = Field(default=None, description="创建人")
    metadata: Dict[str, Any] = Field(default_factory=dict, description="元数据")


class LogEntry(BaseModel):
    timestamp: datetime = Field(default_factory=datetime.now, description="日志时间")
    level: str = Field(default="INFO", description="日志级别")
    service: Optional[str] = Field(default=None, description="服务名称")
    source: str = Field(default="system", description="日志来源")
    message: str = Field(..., description="日志消息")
    metadata: Dict[str, Any] = Field(default_factory=dict, description="附加元数据")


class User(BaseModel):
    user_id: str = Field(..., description="用户ID")
    username: str = Field(..., description="用户名")
    email: EmailStr = Field(..., description="邮箱")
    full_name: Optional[str] = Field(default=None, description="全名")
    is_active: bool = Field(default=True, description="是否激活")
    is_superuser: bool = Field(default=False, description="是否超级管理员")
    created_at: datetime = Field(default_factory=datetime.now, description="创建时间")
    last_login: Optional[datetime] = Field(default=None, description="最后登录时间")


class UserCreate(BaseModel):
    username: str = Field(..., min_length=3, max_length=50, description="用户名")
    email: EmailStr = Field(..., description="邮箱")
    password: str = Field(..., min_length=8, max_length=128, description="密码")
    full_name: Optional[str] = Field(default=None, description="全名")


class Token(BaseModel):
    access_token: str = Field(..., description="访问令牌")
    refresh_token: str = Field(..., description="刷新令牌")
    token_type: str = Field(default="bearer", description="令牌类型")
    expires_in: int = Field(..., description="过期时间(秒)")


class TokenData(BaseModel):
    user_id: Optional[str] = Field(default=None, description="用户ID")
    username: Optional[str] = Field(default=None, description="用户名")
    token_type: Optional[str] = Field(default=None, description="令牌类型")


class ServiceConfig(BaseModel):
    name: str = Field(..., description="服务名称")
    type: str = Field(default="docker", description="服务类型")
    build_type: str = Field(default="docker", description="构建类型")
    build_context: str = Field(default=".", description="构建上下文")
    dockerfile: str = Field(default="Dockerfile", description="Dockerfile路径")
    image: Optional[str] = Field(default=None, description="镜像名称")
    ports: List[str] = Field(default_factory=list, description="端口映射")
    environment: Dict[str, str] = Field(default_factory=dict, description="环境变量")
    volumes: List[str] = Field(default_factory=list, description="数据卷")
    depends_on: List[str] = Field(default_factory=list, description="依赖服务")
    restart_policy: str = Field(default="unless-stopped", description="重启策略")
    health_check: Optional[Dict[str, Any]] = Field(default=None, description="健康检查配置")
    deploy_command: Optional[str] = Field(default=None, description="部署命令")
    build_command: Optional[str] = Field(default=None, description="构建命令")


class ProjectConfig(BaseModel):
    project_id: str = Field(..., description="项目ID")
    name: str = Field(..., description="项目名称")
    description: Optional[str] = Field(default=None, description="项目描述")
    repository_url: Optional[str] = Field(default=None, description="Git仓库URL")
    branch: str = Field(default="main", description="默认分支")
    project_path: str = Field(..., description="项目本地路径")
    services: List[ServiceConfig] = Field(default_factory=list, description="服务配置列表")
    global_environment: Dict[str, str] = Field(default_factory=dict, description="全局环境变量")
    created_at: datetime = Field(default_factory=datetime.now, description="创建时间")
    updated_at: datetime = Field(default_factory=datetime.now, description="更新时间")
    owner: Optional[str] = Field(default=None, description="项目所有者")
    labels: Dict[str, str] = Field(default_factory=dict, description="项目标签")


class Alert(BaseModel):
    alert_id: str = Field(..., description="告警ID")
    level: AlertLevel = Field(default=AlertLevel.INFO, description="告警级别")
    title: str = Field(..., description="告警标题")
    message: str = Field(..., description="告警消息")
    source: str = Field(default="system", description="告警来源")
    metric_type: Optional[str] = Field(default=None, description="指标类型")
    threshold: Optional[float] = Field(default=None, description="阈值")
    current_value: Optional[float] = Field(default=None, description="当前值")
    service: Optional[str] = Field(default=None, description="关联服务")
    is_acknowledged: bool = Field(default=False, description="是否已确认")
    is_resolved: bool = Field(default=False, description="是否已解决")
    created_at: datetime = Field(default_factory=datetime.now, description="创建时间")
    acknowledged_at: Optional[datetime] = Field(default=None, description="确认时间")
    resolved_at: Optional[datetime] = Field(default=None, description="解决时间")
    acknowledged_by: Optional[str] = Field(default=None, description="确认人")
    metadata: Dict[str, Any] = Field(default_factory=dict, description="附加元数据")


class DeploymentHistory(BaseModel):
    deploy_id: str = Field(..., description="部署ID")
    project_id: str = Field(..., description="项目ID")
    project_name: str = Field(default="", description="项目名称")
    service_name: str = Field(..., description="服务名称")
    branch: str = Field(default="main", description="Git分支")
    commit: Optional[str] = Field(default=None, description="Commit哈希")
    commit_message: Optional[str] = Field(default=None, description="Commit消息")
    status: str = Field(..., description="部署状态")
    started_at: datetime = Field(default_factory=datetime.now, description="开始时间")
    finished_at: Optional[datetime] = Field(default=None, description="结束时间")
    duration: float = Field(default=0.0, description="耗时(秒)")
    deployed_by: Optional[str] = Field(default=None, description="部署人")
    log_path: Optional[str] = Field(default=None, description="日志路径")
    backup_id: Optional[str] = Field(default=None, description="关联备份ID")
    rollback_from: Optional[str] = Field(default=None, description="回滚来源部署ID")
    success: bool = Field(default=False, description="是否成功")
    error_message: Optional[str] = Field(default=None, description="错误消息")
