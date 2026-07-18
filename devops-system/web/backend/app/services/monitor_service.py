import time
import socket
from datetime import datetime, timedelta
from typing import Any, Dict, List, Optional
import psutil
from app.core.config import settings
from app.core.logger import get_logger

logger = get_logger(__name__)


class MonitorService:
    def __init__(self):
        self._metrics_history: List[Dict[str, Any]] = []
        self._start_time = time.time()
        self._max_history = 1000
        self._alerts: List[Dict[str, Any]] = []
        self._alert_id = 0

    def get_system_metrics(self) -> Dict[str, Any]:
        try:
            cpu_percent = psutil.cpu_percent(interval=1)
            memory = psutil.virtual_memory()
            disk = psutil.disk_usage('/')
            net_io = psutil.net_io_counters()
            
            metrics = {
                "timestamp": datetime.now().isoformat(),
                "cpu": {
                    "percent": cpu_percent,
                    "count": psutil.cpu_count(),
                    "count_logical": psutil.cpu_count(logical=True)
                },
                "memory": {
                    "total": memory.total,
                    "available": memory.available,
                    "used": memory.used,
                    "percent": memory.percent,
                    "total_gb": round(memory.total / (1024**3), 2),
                    "used_gb": round(memory.used / (1024**3), 2),
                    "available_gb": round(memory.available / (1024**3), 2)
                },
                "disk": {
                    "total": disk.total,
                    "used": disk.used,
                    "free": disk.free,
                    "percent": disk.percent,
                    "total_gb": round(disk.total / (1024**3), 2),
                    "used_gb": round(disk.used / (1024**3), 2),
                    "free_gb": round(disk.free / (1024**3), 2)
                },
                "network": {
                    "bytes_sent": net_io.bytes_sent,
                    "bytes_recv": net_io.bytes_recv,
                    "packets_sent": net_io.packets_sent,
                    "packets_recv": net_io.packets_recv
                },
                "boot_time": datetime.fromtimestamp(psutil.boot_time()).isoformat()
            }
            
            self._metrics_history.append(metrics)
            if len(self._metrics_history) > self._max_history:
                self._metrics_history = self._metrics_history[-self._max_history:]
            
            self._check_alerts(metrics)
            
            return metrics
        except Exception as e:
            logger.error(f"获取系统指标失败: {e}")
            return {
                "timestamp": datetime.now().isoformat(),
                "error": str(e)
            }

    def _check_alerts(self, metrics: Dict[str, Any]) -> None:
        if "error" in metrics:
            return
        
        alerts_to_add = []
        
        cpu_percent = metrics["cpu"]["percent"]
        if cpu_percent > settings.monitoring.cpu_threshold:
            alerts_to_add.append({
                "level": "warning",
                "type": "cpu",
                "message": f"CPU使用率过高: {cpu_percent}%",
                "value": cpu_percent
            })
        
        mem_percent = metrics["memory"]["percent"]
        if mem_percent > settings.monitoring.memory_threshold:
            alerts_to_add.append({
                "level": "warning",
                "type": "memory",
                "message": f"内存使用率过高: {mem_percent}%",
                "value": mem_percent
            })
        
        disk_percent = metrics["disk"]["percent"]
        if disk_percent > settings.monitoring.disk_threshold:
            alerts_to_add.append({
                "level": "critical",
                "type": "disk",
                "message": f"磁盘使用率过高: {disk_percent}%",
                "value": disk_percent
            })
        
        for alert in alerts_to_add:
            self._alert_id += 1
            alert["id"] = self._alert_id
            alert["timestamp"] = datetime.now().isoformat()
            alert["acknowledged"] = False
            self._alerts.append(alert)
            
            logger.warning(f"告警: {alert['message']}")
        
        self._alerts = [a for a in self._alerts if not a.get("resolved", False)][-100:]

    def get_metrics_history(self, minutes: int = 60, points: int = 100) -> List[Dict[str, Any]]:
        cutoff = datetime.now() - timedelta(minutes=minutes)
        cutoff_str = cutoff.isoformat()
        filtered = [m for m in self._metrics_history if m.get("timestamp", "") >= cutoff_str]
        
        if len(filtered) > points:
            step = len(filtered) // points
            filtered = filtered[::step]
        
        return filtered

    def check_port(self, host: str, port: int, timeout: float = 2.0) -> bool:
        try:
            sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            sock.settimeout(timeout)
            result = sock.connect_ex((host, port))
            sock.close()
            return result == 0
        except Exception:
            return False

    def check_service_health(self, services: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
        results = []
        for svc in services:
            port = svc.get("port")
            status = "unknown"
            if port:
                status = "running" if self.check_port("localhost", port) else "stopped"
            results.append({
                "name": svc.get("name", "unknown"),
                "type": svc.get("type", "service"),
                "port": port,
                "status": status
            })
        return results

    def get_alerts(self, level: Optional[str] = None, unacknowledged_only: bool = False) -> List[Dict[str, Any]]:
        alerts = self._alerts
        if level:
            alerts = [a for a in alerts if a.get("level") == level]
        if unacknowledged_only:
            alerts = [a for a in alerts if not a.get("acknowledged", False)]
        return list(reversed(alerts))

    def acknowledge_alert(self, alert_id: int) -> bool:
        for alert in self._alerts:
            if alert.get("id") == alert_id:
                alert["acknowledged"] = True
                alert["acknowledged_at"] = datetime.now().isoformat()
                return True
        return False

    def get_resource_summary(self) -> Dict[str, Any]:
        uptime_seconds = time.time() - self._start_time
        days = int(uptime_seconds // 86400)
        hours = int((uptime_seconds % 86400) // 3600)
        minutes = int((uptime_seconds % 3600) // 60)
        
        uptime_human = f"{days}天{hours}小时{minutes}分钟" if days > 0 else f"{hours}小时{minutes}分钟"
        
        return {
            "uptime_seconds": int(uptime_seconds),
            "uptime_human": uptime_human,
            "metrics_count": len(self._metrics_history),
            "alerts_count": len(self._alerts),
            "unacknowledged_alerts": len([a for a in self._alerts if not a.get("acknowledged", False)])
        }

    def get_process_list(self, limit: int = 20) -> List[Dict[str, Any]]:
        processes = []
        for proc in psutil.process_iter(['pid', 'name', 'cpu_percent', 'memory_percent', 'status']):
            try:
                info = proc.info
                processes.append(info)
            except (psutil.NoSuchProcess, psutil.AccessDenied):
                pass
        
        processes.sort(key=lambda x: x.get('cpu_percent', 0), reverse=True)
        return processes[:limit]
